#!/usr/bin/env bash
set -euo pipefail
levnote_run=tasks/s378-evidence/run02
mkdir "$levnote_run"
date -u +%Y-%m-%dT%H:%M:%S.%NZ > "$levnote_run/lock-requested.txt"
exec 9>/tmp/levnote-native-go.slot.lock
if flock -n 9; then
  printf 'immediate\n' > "$levnote_run/lock-mode.txt"
else
  printf 'conflict-waited\n' > "$levnote_run/lock-mode.txt"
  flock 9
fi
date -u +%Y-%m-%dT%H:%M:%S.%NZ > "$levnote_run/lock-acquired.txt"
python3 tasks/s378-evidence/run02.py
date -u +%Y-%m-%dT%H:%M:%S.%NZ > "$levnote_run/lock-release-requested.txt"
flock -u 9
date -u +%Y-%m-%dT%H:%M:%S.%NZ > "$levnote_run/lock-released.txt"
