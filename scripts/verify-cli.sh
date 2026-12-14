#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PMGR_HOME="${PMGR_HOME:-$ROOT/.verify-home}"
rm -rf "$PMGR_HOME"
mkdir -p "$PMGR_HOME"
BIN="$ROOT/bin/pmgr"
test -x "$BIN" || (cd "$ROOT" && go build -o bin/pmgr ./cmd/pmgr)
FIX="/workspace/pmgr-fixtures"
"$BIN" add "$FIX/single-docs"
"$BIN" start single-docs
sleep 1
"$BIN" status single-docs | grep 运行中
"$BIN" stop single-docs
echo OK
