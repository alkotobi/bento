#!/usr/bin/env bash
# scan_secrets.sh — refuse obvious secrets/cookies/tokens in tracked source
# (AGENTS.md: never commit secrets, cookies, tokens, personal data). Scoped to
# source files to avoid tripping on comments/docs that merely mention the word.
set -euo pipefail
patterns='(api[_-]?key[[:space:]]*[:=]|secret[[:space:]]*[:=][[:space:]]*["'\''`][^"'\''`]+|token[[:space:]]*[:=][[:space:]]*["'\''`][^"'\''`]+|password[[:space:]]*[:=][[:space:]]*["'\''`][^"'\''`]+|passwd[[:space:]]*[:=]|cookie[[:space:]]*[:=][[:space:]]*["'\''`][^"'\''`]+|bearer[[:space:]]+[A-Za-z0-9._-]{8,}|AKIA[0-9A-Z]{16})'
bad=0
scan_text() {
  local label="$1"
  if grep -nEi "$patterns" >/dev/null 2>&1; then
    printf '%s: possible secret:\n' "$label"
    grep -nEi "$patterns" | sed 's/^/   /' || true
    bad=1
  fi
}

while IFS= read -r f; do
  [ -f "$f" ] || continue
  scan_text "$f" < "$f"
done < <(find . -type f \
  \( -name '*.go' -o -name '*.ts' -o -name '*.vue' -o -name '*.js' -o -name '*.c' \) \
  -not -path '*/.git/*' \
  -not -path '*/node_modules/*' \
  -not -path '*/dist/*' \
  -not -path './bin/*' \
  -not -path './data/*' \
  -not -path './tmp/*' 2>/dev/null)

while IFS= read -r f; do
  [ -f "$f" ] || continue
  if command -v unzip >/dev/null 2>&1; then
    unzip -p "$f" project.json 2>/dev/null | scan_text "$f:project.json" || true
  fi
done < <(find . -type f -name '*.bento' -not -path '*/.git/*' -not -path './tmp/*' 2>/dev/null)

exit "$bad"
