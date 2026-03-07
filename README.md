# spikeByte 

# System Architecture

```
workload.sh
     │
     │ generates database traffic
     ▼
PostgreSQL Primary  ───────► PostgreSQL Standby
     │                           │
     │ metrics                   │ replication
     ▼                           ▼
     _____________________________
                  |
                  ▼
             pgwatch collector
                  │
                  ▼
             Prometheus
                  │
                  ▼
             Grafana dashboards
                  │
                  ▼
             main.go (context engine)
```

The Go program acts as a **signal processing layer** that converts raw PostgreSQL counters into meaningful metrics.

---

# Prerequisites

Required software:

* Docker
* Docker Compose
* Go 1.21+
* Git

Verify installation:

```bash
docker --version
docker compose version
go version
```

---

# Clone the pgwatch repo

The monitoring stack is based on **[pgwatch](https://github.com/cybertec-postgresql/pgwatch/) v5**.

```bash
git clone https://github.com/cybertec-postgresql/pgwatch
cd pgwatch
git checkout v5.0.0
```

---

# Start the monitoring stack

Start all services using Docker Compose:

```bash
docker compose -f docker/docker-compose.yml up -d
```

This launches several containers.

Verify:

```bash
docker ps
```

Expected services:

| Container        | Purpose             |
| ---------------- | ------------------- |
| postgres         | primary database    |
| postgres-standby | replication standby |
| pgwatch          | metrics collector   |
| prometheus       | time-series metrics |
| grafana          | dashboards          |
| pgpool           | connection pooling  |
| pgbouncer        | connection pooling  |

---

# Step 3 — Access Grafana

Open the monitoring dashboard:

```
http://localhost:3000
```

Default credentials:

```
username: admin
password: pgwatchadmin
```

Incase login fails:

```bash
docker exec grafana grafana-cli admin reset-admin-password pgwatchadmin
docker restart grafana
```

---

# Verify pgwatch metrics

The pgwatch exporter exposes metrics at:

```
http://localhost:9187/metrics
```

Test:

```bash
curl http://localhost:9187/metrics
```

You should see Prometheus-style metrics output.

---

# Initialize the benchmark schema

The workload generator relies on `pgbench`.

Initialize benchmark tables:

```bash
docker exec -it postgres pgbench -U postgres -i -s 50 postgres
```

This creates tables:

```
pgbench_accounts
pgbench_branches
pgbench_history
pgbench_tellers
```

These tables are used for synthetic workload generation.

---

# Confirm replication is running

Check replication status:

```bash
docker exec -it postgres psql -U postgres
```

Then run:

```sql
SELECT * FROM pg_stat_replication;
```

You should see the standby connected with state:

```
streaming
```

---

# Build the Go context engine

Install dependencies:

```bash
go mod tidy
```

Run the program:

```bash
go run main.go
```

Expected startup message:

```
Connected to Postgres. Context engine started.
```

The program polls PostgreSQL every **10 seconds**.

---

# Run the workload generator

Start the production simulation in another terminal:

```bash
bash workload.sh
```

The script runs for **1 hour(3600)** and simulates multiple traffic patterns.

Phases include:

| Phase                    | Description                |
| ------------------------ | -------------------------- |
| Read-heavy traffic       | reporting workloads        |
| Write-heavy workload     | transaction load           |
| Traffic spike            | burst connections          |
| Long-running transaction | lock contention simulation |
| Idle period              | realistic quiet periods    |

---

### Example Output from `main.go`

The context engine monitors multiple databases within the instance. During the transition from an idle state to the production simulation, the engine captures the following delta transitions:

**Idle Period (Baseline):**

```text
2026/03/08 04:02:46 db=postgres tps=0.20 rollbacks/s=0.00 cache_hit=100.00%
2026/03/08 04:02:46 db=pgwatch tps=0.00 rollbacks/s=0.00 cache_hit=100.00%
2026/03/08 04:02:56 db=postgres tps=0.20 rollbacks/s=0.00 cache_hit=100.00%

```

**Workload Phase (Active Traffic):**

```text
2026/03/08 04:05:12 db=postgres tps=2819.37 rollbacks/s=0.00 cache_hit=99.42%
2026/03/08 04:05:22 db=postgres tps=51128.71 rollbacks/s=0.00 cache_hit=98.15%
anomaly detected: traffic_spike db=postgres tps=51128.71

```

### Anomaly Logic Applied

Based on the `workload.sh` simulation, the engine flags the following states:

| Condition          | Observed in Logs   | System Significance                                                    |
| ------------------ | ------------------ | ---------------------------------------------------------------------- |
| **High Read Load** | `tps=51128.71`     | Exceeds 10k threshold; indicates reporting/heavy-read phase.           |
| **Write Workload** | `tps=2819.37`      | TPC-B synthetic transactions; increases WAL generation.                |
| **Cache Pressure** | `cache_hit=98.15%` | A dip from 100% indicates the working set is exceeding shared buffers. |
| **Idle State**     | `tps=0.20`         | Baseline background noise; no active application traffic.              |

---

# Observing the System

While the workload runs, you can observe in [Replication Dashboard](http://localhost:3000/d/replication-prometheus/replication-prometheus?orgId=1&from=now-15m&to=now&timezone=browser&var-dbname=$__all&var-agg_interval=5m&refresh=5m):

### Grafana dashboards

Key panels include:

* WAL generation rate
* transaction activity
* replication lag
* database load

### Go context engine output

The Go program prints **derived signals** calculated from PostgreSQL statistics.

---

# Why Delta Calculations Matter

PostgreSQL statistics are cumulative counters.

Example:

```
xact_commit = 1,000,000
```

This number alone is meaningless.

Instead we calculate **deltas between snapshots**:

```
TPS = (current_commit - previous_commit) / interval
```

This reveals the **actual velocity of the database**.

---

# Current Limitations

This prototype intentionally remains simple.

Current limitations:

* metrics are shown in terminal
* no external storage for signals
* limited anomaly detection rules
* only `pg_stat_database` is analyzed
