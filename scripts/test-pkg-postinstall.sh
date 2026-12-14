#!/usr/bin/env bash
# Simulate scripts/pkg/postinstall against a fake root. Does not touch /usr/local/bin.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="$ROOT/scripts/pkg/postinstall"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/pmgr-postinstall-XXXXXX")"
cleanup() { rm -rf "$WORK"; }
trap cleanup EXIT

fake_root="$WORK/root"
app_pmgr="$fake_root/Applications/ProjectManager.app/Contents/Resources/pmgr"
link_dir="$fake_root/usr/local/bin"
link="$link_dir/pmgr"

mkdir -p "$(dirname "$app_pmgr")"
printf '%s\n' '#!/bin/sh' 'echo fake-pmgr' > "$app_pmgr"
chmod +x "$app_pmgr"

run_postinstall() {
  local script="$WORK/postinstall-run"
  sed \
    -e "s|/Applications/ProjectManager.app/Contents/Resources/pmgr|$app_pmgr|g" \
    -e "s|/usr/local/bin|$link_dir|g" \
    "$SRC" > "$script"
  chmod +x "$script"
  bash "$script"
}

pass=0
fail=0
assert() {
  local name="$1"
  shift
  if "$@"; then
    echo "PASS: $name"
    pass=$((pass + 1))
  else
    echo "FAIL: $name" >&2
    fail=$((fail + 1))
  fi
}

echo "== case 1: no link yet, create symlink =="
rm -rf "$link_dir"
run_postinstall
assert "link created" test -L "$link"
assert "link target" test "$(readlink "$link")" = "$app_pmgr"

echo "== case 2: already our link, keep =="
before="$(readlink "$link")"
run_postinstall
assert "still our link" test "$(readlink "$link")" = "$before"

echo "== case 3: other symlink, do not overwrite =="
rm -f "$link"
ln -s /tmp/other-pmgr "$link"
run_postinstall
assert "other symlink kept" test "$(readlink "$link")" = "/tmp/other-pmgr"

echo "== case 4: regular file, do not overwrite =="
rm -f "$link"
echo 'not-ours' > "$link"
run_postinstall
assert "regular file kept" test -f "$link"
assert "not a symlink" test ! -L "$link"
assert "regular file content" test "$(cat "$link")" = "not-ours"

echo "== case 5: missing /usr/local/bin, create dir + link =="
rm -rf "$fake_root/usr"
run_postinstall
assert "bin dir created" test -d "$link_dir"
assert "link created after mkdir" test -L "$link"
assert "link target after mkdir" test "$(readlink "$link")" = "$app_pmgr"

echo "== case 6: bundled binary missing -> exit 1 =="
rm -f "$app_pmgr"
set +e
run_postinstall
code=$?
set -e
assert "missing binary fails" test "$code" -eq 1
mkdir -p "$(dirname "$app_pmgr")"
printf '%s\n' '#!/bin/sh' > "$app_pmgr"
chmod +x "$app_pmgr"

echo
echo "Result: $pass passed, $fail failed"
test "$fail" -eq 0
