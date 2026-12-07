#!/usr/bin/env bash
# mysql_integration.sh — run the MySQL provider conformance suite against a live
# server (ADR-013). If BENTO_MYSQL_DSN is set it is used directly (CI service
# container); otherwise an isolated throwaway mysqld is initialized under ./tmp,
# started on a private unix socket, tested, and removed. No credentials or
# persistent databases are touched.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_BIN="${GO:-go}"
readonly TEST_PATTERN='^TestMySQLProviderConformance$'

run_suite() {
  local dsn="$1"
  BENTO_MYSQL_DSN="$dsn" "$GO_BIN" test -tags integration -count=1 \
    -run "$TEST_PATTERN" -v ./internal/database
}

if [[ -n "${BENTO_MYSQL_DSN:-}" ]]; then
  echo "integration-mysql: using BENTO_MYSQL_DSN from the environment"
  cd "$REPO_ROOT"
  run_suite "$BENTO_MYSQL_DSN"
  exit 0
fi

if ! command -v mysqld >/dev/null 2>&1; then
  echo "integration-mysql: mysqld not found." >&2
  echo "Install MySQL/MariaDB locally or set BENTO_MYSQL_DSN to an empty-database server." >&2
  exit 1
fi
if ! command -v mysqladmin >/dev/null 2>&1; then
  echo "integration-mysql: mysqladmin not found (ships with the MySQL client)." >&2
  exit 1
fi

# Resolve the mysqld symlink so --basedir points at the real install prefix.
resolve_symlink() {
  local target="$1" dir
  while [[ -L "$target" ]]; do
    dir="$(cd -P "$(dirname "$target")" && pwd)"
    target="$(readlink "$target")"
    [[ "$target" = /* ]] || target="$dir/$target"
  done
  printf '%s\n' "$target"
}

MYSQLD_BIN="$(resolve_symlink "$(command -v mysqld)")"
BASEDIR="$(cd -P "$(dirname "$MYSQLD_BIN")/.." && pwd)"

mkdir -p "$REPO_ROOT/tmp"
TMP_DIR="$(mktemp -d "$REPO_ROOT/tmp/bento-mysql.XXXXXX")"
DATADIR="$TMP_DIR/data"
SOCKET="$TMP_DIR/mysql.sock"
PIDFILE="$TMP_DIR/mysql.pid"
LOGFILE="$TMP_DIR/mysql.err"
SERVER_PID=""

cleanup() {
  local code=$?
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP_DIR"
  exit "$code"
}
trap cleanup EXIT INT TERM

echo "integration-mysql: initializing throwaway server under $TMP_DIR"
if ! mysqld --no-defaults --initialize-insecure --basedir="$BASEDIR" \
  --datadir="$DATADIR" --log-error="$LOGFILE"; then
  echo "integration-mysql: initialize failed; last log lines:" >&2
  tail -n 20 "$LOGFILE" >&2 || true
  exit 1
fi

echo "integration-mysql: starting server"
mysqld --no-defaults --basedir="$BASEDIR" --datadir="$DATADIR" \
  --socket="$SOCKET" --pid-file="$PIDFILE" --log-error="$LOGFILE" \
  --skip-networking --mysqlx=0 --user="$(id -un)" &
SERVER_PID=$!

ready=0
for _ in $(seq 1 120); do
  if mysqladmin --no-defaults --socket="$SOCKET" -uroot ping >/dev/null 2>&1; then
    ready=1
    break
  fi
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then
    break
  fi
  sleep 0.25
done
if [[ "$ready" -ne 1 ]]; then
  echo "integration-mysql: server did not become ready; last log lines:" >&2
  tail -n 20 "$LOGFILE" >&2 || true
  exit 1
fi

cd "$REPO_ROOT"
run_suite "root@unix($SOCKET)/"
