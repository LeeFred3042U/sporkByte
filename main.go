package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	connString   = "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable"
	pollInterval = 10 * time.Second
	queryTimeout = 5 * time.Second
)

type DBStats struct {
	Commits   int64
	Rollbacks int64
	Hits      int64
	Reads     int64
	Timestamp time.Time
}

func main() {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		log.Fatalf("failed to create pool: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to Postgres. Context engine started.")

	state := make(map[string]DBStats)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for range ticker.C {
		if err := collectAndAnalyze(ctx, pool, state); err != nil {
			log.Printf("metrics collection error: %v", err)
		}
	}
}

func collectAndAnalyze(ctx context.Context, pool *pgxpool.Pool, state map[string]DBStats) error {
	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := pool.Query(queryCtx, `
		SELECT
			datname,
			xact_commit,
			xact_rollback,
			blks_hit,
			blks_read
		FROM pg_stat_database
		WHERE datname NOT IN ('template0','template1')
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	now := time.Now()

	for rows.Next() {
		var dbname string
		var commit, rollback, hit, read int64

		if err := rows.Scan(&dbname, &commit, &rollback, &hit, &read); err != nil {
			return err
		}

		prev, exists := state[dbname]

		state[dbname] = DBStats{
			Commits:   commit,
			Rollbacks: rollback,
			Hits:      hit,
			Reads:     read,
			Timestamp: now,
		}

		if !exists {
			continue
		}

		elapsed := now.Sub(prev.Timestamp).Seconds()
		if elapsed <= 0 {
			continue
		}

		commitDelta := commit - prev.Commits
		rollbackDelta := rollback - prev.Rollbacks
		hitDelta := hit - prev.Hits
		readDelta := read - prev.Reads

		if commitDelta < 0 {
			commitDelta = 0
		}
		if rollbackDelta < 0 {
			rollbackDelta = 0
		}
		if hitDelta < 0 {
			hitDelta = 0
		}
		if readDelta < 0 {
			readDelta = 0
		}

		tps := float64(commitDelta) / elapsed
		rollbackRate := float64(rollbackDelta) / elapsed

		totalIO := hitDelta + readDelta
		hitRatio := 100.0
		if totalIO > 0 {
			hitRatio = float64(hitDelta) / float64(totalIO) * 100
		}

		log.Printf(
			"db=%s tps=%.2f rollbacks/s=%.2f cache_hit=%.2f%%",
			dbname,
			tps,
			rollbackRate,
			hitRatio,
		)

		if hitRatio < 90 {
			log.Printf("anomaly detected: cache_efficiency_drop db=%s hit_ratio=%.2f%%", dbname, hitRatio)
		}

		if rollbackDelta > 10 {
			log.Printf("anomaly detected: rollback_spike db=%s rollbacks=%d", dbname, rollbackDelta)
		}

		if tps > 1000 {
			log.Printf("anomaly detected: traffic_spike db=%s tps=%.2f", dbname, tps)
		}
	}

	return rows.Err()
}
