#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/tmplknit" ./cmd/tmplknit

"$TMP_DIR/tmplknit" version | grep -q "tmplknit v"

"$TMP_DIR/tmplknit" demo > "$TMP_DIR/demo.txt"
grep -q "DOUBLE_BOS_BUG" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

"$TMP_DIR/tmplknit" init --family chatml > "$TMP_DIR/chatml.json"
"$TMP_DIR/tmplknit" audit "$TMP_DIR/chatml.json" --fail-on low | grep -q "100/100 (Grade A)"

echo "smoke test passed"
