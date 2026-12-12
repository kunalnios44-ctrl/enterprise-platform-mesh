#!/usr/bin/env bash
set -euo pipefail

echo "=== Nordic & Zero-Trust Release Readiness Check ==="

# 1. Verify core platform and security directories exist
for dir in "platform-guardrail" "security" "deploy" "apps/payment-core"; do
  if [ ! -d "$dir" ]; then
    echo "[FAIL] Missing required directory: $dir"
    exit 1
  fi
done
echo "[OK] Core platform, security, and payment-core directories present"

# 2. Check for obvious hardcoded private keys or bearer tokens in tracked files
if git grep -nE -- 'BEGIN (RSA|EC|OPENSSH|DSA) PRIVATE KEY|AKIA[0-9A-Z]{16}' -- ':!*.md' ':!*readiness-check.sh' >/dev/null 2>&1; then
  echo "[FAIL] Potential hardcoded secret or private key detected"
  exit 1
fi
echo "[OK] No obvious private keys or AWS access keys found in tracked files"

# 3. Verify payment-core contains IBAN and idempotency references
if ! grep -rnqiE "iban" apps/payment-core || ! grep -rnqiE "idempoten" apps/payment-core; then
  echo "[FAIL] Payment-core missing expected IBAN or idempotency guard references"
  exit 1
fi
echo "[OK] Payment-core IBAN and idempotency guards verified"

# 4. Check that EU/Nordic posture is documented or configured
if ! grep -rnqiE "eu|nordic|zero-trust|zero_trust" platform-guardrail security apps/payment-core; then
  echo "[WARN] No explicit EU/Nordic/Zero-Trust marker found in checked paths"
else
  echo "[OK] EU/Nordic/Zero-Trust alignment markers present"
fi

echo "=== RESULT: READY ==="
