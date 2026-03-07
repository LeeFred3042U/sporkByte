#!/bin/bash

END=$((SECONDS+3600))  # run for 1 hour

while [ $SECONDS -lt $END ]; do

  WRITE_CLIENTS=$((RANDOM%15 + 10))   # 10–25
  READ_CLIENTS=$((RANDOM%20 + 10))    # 10–30
  SPIKE_CLIENTS=$((RANDOM%20 + 20))   # 20–40

  WRITE_TIME=$((RANDOM%120 + 60))     # 1–3 min
  READ_TIME=$((RANDOM%180 + 60))      # 1–4 min
  SPIKE_TIME=$((RANDOM%60 + 30))      # 30–90 sec

  echo "Phase 1: Read-heavy background traffic ($READ_CLIENTS clients)"

  docker exec postgres pgbench \
    -U postgres \
    -S \
    -c $READ_CLIENTS \
    -j 4 \
    -T $READ_TIME postgres

  sleep $((RANDOM%30 + 20))


  echo "Phase 2: Write-heavy workload ($WRITE_CLIENTS clients)"

  docker exec postgres pgbench \
    -U postgres \
    -c $WRITE_CLIENTS \
    -j 4 \
    -T $WRITE_TIME postgres

  sleep $((RANDOM%20 + 10))


  if (( RANDOM % 3 == 0 )); then
    echo "Phase 3: Traffic spike ($SPIKE_CLIENTS clients)"

    docker exec postgres pgbench \
      -U postgres \
      -c $SPIKE_CLIENTS \
      -j 6 \
      -T $SPIKE_TIME postgres

    sleep $((RANDOM%20 + 10))
  fi


  if (( RANDOM % 4 == 0 )); then
    echo "Phase 4: Long running transaction"

    docker exec postgres psql -U postgres -d postgres -c "
      BEGIN;
      UPDATE pgbench_accounts
      SET abalance = abalance + 1
      WHERE aid < 50000;
      SELECT pg_sleep(30);
      COMMIT;
    "

    sleep $((RANDOM%20 + 10))
  fi


  echo "Phase 5: Quiet period (application idle)"
  sleep $((RANDOM%60 + 30))

done
