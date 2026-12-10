#!/bin/bash
# Healthy when the most recent backup succeeded and is recent enough. Before the
# first scheduled run, the container counts as healthy for one interval after
# start. Any failure newer than the last success makes it unhealthy, so
# `docker ps` shows a broken backup the morning after.
set -euo pipefail

MAX_AGE=$(( ${BACKUP_MAX_AGE_HOURS:-26} * 3600 ))
NOW=$(date -u +%s)
STATE=/var/lib/backup
read_ts() { [ -f "$STATE/$1" ] && cat "$STATE/$1" || echo 0; }

success=$(read_ts last_success)
failure=$(read_ts last_failure)
started=$(read_ts started)

if [ "$failure" -gt "$success" ]; then
  echo "last backup failed at $(date -u -d "@$failure")"
  exit 1
fi
if [ "$success" -gt 0 ]; then
  if [ $(( NOW - success )) -le "$MAX_AGE" ]; then
    echo "last backup succeeded at $(date -u -d "@$success")"
    exit 0
  fi
  echo "last success at $(date -u -d "@$success") is older than ${BACKUP_MAX_AGE_HOURS:-26}h"
  exit 1
fi
if [ $(( NOW - started )) -le "$MAX_AGE" ]; then
  echo "no backup yet; container started $(date -u -d "@$started")"
  exit 0
fi
echo "no successful backup since the container started $(date -u -d "@$started")"
exit 1
