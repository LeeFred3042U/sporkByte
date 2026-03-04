# spikeByte: PostgreSQL Metrics Probe (Go)

## Overview

This repository contains a small Go program that connects to a running PostgreSQL instance and extracts runtime database metrics using PostgreSQL system views.

The goal of this project was to:

* Set up a monitored PostgreSQL environment using Docker
* Connect to the database from Go using `pgx`
* Query PostgreSQL internal statistics (`pg_stat_database`)
* Compute a derived metric (cache hit ratio)
* Validate that metrics change in real time as database activity occurs

This project acts as a **minimal prototype for a database observability collector**, which can later be extended into an AI-assisted database diagnostics tool.

---

# Architecture

The environment consists of two containers:

```
+---------------------+
| monitored-postgres  |
| PostgreSQL 15       |
+----------+----------+
           |
           | SQL metrics
           |
+----------v----------+
| Go Metrics Probe    |
| (this repository)   |
+---------------------+
```

PostgreSQL exposes runtime statistics through internal views such as:

```
pg_stat_database
pg_stat_activity
pg_stat_bgwriter
pg_stat_user_tables
```

The Go program queries these views and extracts signals useful for performance analysis.

---

# Environment Setup

The monitored database is started with Docker.

```bash
docker run -d --name monitored-postgres -e POSTGRES_PASSWORD=postgres -p 5433:5432 postgres:15
```

This exposes PostgreSQL on:

```
localhost:5433
```

The Go program connects using:

```
postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable
```

---

# Go Program

The program uses the `pgx` PostgreSQL driver.

Main steps performed:

1. Connect to PostgreSQL
2. Query runtime statistics
3. Compute cache hit ratio
4. Print metrics in a readable format

Query used:

```sql
SELECT
    now(),
    datname,
    xact_commit,
    xact_rollback,
    blks_hit,
    blks_read
FROM pg_stat_database
WHERE datname = 'postgres';
```

---

# Cache Hit Ratio

The program computes the PostgreSQL cache hit ratio:

```
hit_ratio = blks_hit / (blks_hit + blks_read) * 100
```

This metric indicates how efficiently PostgreSQL uses its buffer cache.

Typical values:

| Hit Ratio | Interpretation         |
| --------- | ---------------------- |
| > 99%     | Excellent              |
| 95–99%    | Acceptable             |
| < 95%     | Potential I/O pressure |

---

# Example Output

```
connected to monitored postgres
2026-03-04T22:35:27+05:30 | postgres | commits=55 | rollbacks=0 | hit_ratio=96.72%
```

Fields:

| Field     | Description             |
| --------- | ----------------------- |
| timestamp | time of observation     |
| database  | database name           |
| commits   | successful transactions |
| rollbacks | aborted transactions    |
| hit_ratio | buffer cache efficiency |

---

# Observed Behavior

During repeated runs:

* commit counters increased
* hit ratio gradually improved
* no rollbacks occurred

Example trend. See [`logs.log`](./logs.log) for additional information. The file contains the terminal output.

```
Hit Ratio:
94.24%
94.70%
95.01%
95.54%
95.97%
96.37%
96.72%
```

This behavior is expected because repeated queries warm PostgreSQL's buffer cache.
---

# What This Prototype Demonstrates

This project demonstrates the ability to:

* programmatically access PostgreSQL runtime metrics
* compute derived performance indicators
* observe database behavior in real time

This forms the **foundation for higher-level analysis systems** such as:

* automated performance diagnostics
* anomaly detection
* AI-based database agents

---

# Limitations

This prototype intentionally remains simple.

It currently:

* reads only one statistics view
* runs as a manual CLI program
* prints metrics rather than storing them
