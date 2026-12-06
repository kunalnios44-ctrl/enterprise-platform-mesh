#!/usr/bin/env bash
set -euo pipefail

echo "=== Enterprise Platform Config Sanity Check ==="

# 1. Verify shell scripts in deploy/ have valid bash syntax
for sh_file in deploy/*.sh; do
  [ -e "$sh_file" ] || continue
  bash -n "$sh_file"
  echo "[OK] Syntax valid: $sh_file"
done

# 2. Validate JSON files if python3 is available
if command -v python3 >/dev/null 2>&1; then
  while IFS= read -r -d '' json_file; do
    python3 -m json.tool "$json_file" >/dev/null
    echo "[OK] JSON valid: $json_file"
  done < <(find . -maxdepth 3 -name "*.json" -not -path "./.git/*" -print0)
fi

echo "=== SANITY CHECK PASSED ==="
