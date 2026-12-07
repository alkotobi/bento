#!/usr/bin/env bash
# check_size.sh — enforce the hard 1000-line file cap (target 800) from AGENTS.md
# command 1. Fails the build on files over the hard cap.
set -euo pipefail
HARD="${LINE_CAP:-1000}"
TARGET="${LINE_TARGET:-800}"
bad=0
while IFS= read -r f; do
  [ -f "$f" ] || continue
  n=$(wc -l < "$f" | tr -d ' ')
  if [ "$n" -gt "$HARD" ]; then
    printf 'HARD: %s: %s lines (cap %s)\n' "$f" "$n" "$HARD"
    bad=1
  elif [ "$n" -gt "$TARGET" ]; then
    printf 'warn: %s: %s lines (> target %s)\n' "$f" "$n" "$TARGET"
  fi
done < <(find core internal cmd -name '*.go' 2>/dev/null)
exit "$bad"
