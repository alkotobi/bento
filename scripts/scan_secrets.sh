#!/usr/bin/env bash
# scan_secrets.sh — refuse obvious secrets/cookies/tokens in tracked source
# (AGENTS.md: never commit secrets, cookies, tokens, personal data). Scoped to
# source files to avoid tripping on comments/docs that merely mention the word.
set -euo pipefail
patterns='(api[_-]?key|secret|token|password|passwd|cookie|bearer|[A-Za-z0-9_+]{40,}|AKIA[0-9A-Z]{16})'
bad=0
while IFS= read -r f; do
  [ -f "$f" ] || continue
  if grep -nEi "$patterns" "$f" >/dev/null 2>&1; then
    printf '%s: possible secret:\n' "$f"
    grep -nEi "$patterns" "$f" | sed 's/^/   /' || true
    bad=1
  fi
done < <(find . -type f \
  -name \( '*.go' -o '*.ts' -o '*.vue' -o '*.js' -o '*.c' \) \
  -not -path './.git/*' \
  -not -path './node_modules/*' \
  -not -path './bin/*' \
  -not -path './data/*' 2>/dev/null)
exit "$bad"
