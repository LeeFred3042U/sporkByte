
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	conn, err := pgx.Connect(
		ctx,
		"postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable",
	)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	fmt.Println("connected to monitored postgres")

	rows, err := conn.Query(ctx, `
		SELECT
			now(),
			datname,
			xact_commit,
			xact_rollback,
			blks_hit,
			blks_read
		FROM pg_stat_database
		WHERE datname NOT IN ('template0','template1')
	`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	for rows.Next() {

		var ts time.Time
		var dbname string
		var commit, rollback int64
		var hit, read int64

		err := rows.Scan(&ts, &dbname, &commit, &rollback, &hit, &read)
		if err != nil {
			panic(err)
		}

		total := hit + read
		ratio := 0.0
		if total > 0 {
			ratio = float64(hit) / float64(total) * 100
		}

		fmt.Printf(
			"%s | %s | commits=%d | rollbacks=%d | hit_ratio=%.2f%%\n",
			ts.Format(time.RFC3339),
			dbname,
			commit,
			rollback,
			ratio,
		)
	}

	if rows.Err() != nil {
		panic(rows.Err())
	}
}
