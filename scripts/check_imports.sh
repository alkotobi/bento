#!/usr/bin/env bash
# check_imports.sh — enforce AGENTS.md command 3: dependencies point downward only.
# "core" must import nothing from the rest of bento. It may import only the
# standard library and third (non-internal) dependencies.
set -euo pipefail
bad=0
while IFS= read -r f; do
  # Print import paths that point back into the bento module (internal packages).
  hits=$(
    awk '
      /import \(/{block=1; next}
      /\)/{block=0}
      /import /{line=$0}
      block {print}
      !block {if (line ~ /import /){print line; line=""}}
    ' "$f" \
      | sed 's/[()\"]//g' \
      | grep -E 'bento/' || true
  )
  if [ -n "$hits" ]; then
    printf '%s imports bento internal packages (core must not):\n' "$f"
    printf '%s\n' "$hits" | sed 's/^/   /'
    bad=1
  fi
done < <(find core -name '*.go' 2>/dev/null)
exit "$bad"
