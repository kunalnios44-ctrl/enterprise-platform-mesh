# ADR-003: Disaster-Recovery and SLO Readiness Gates

## 1. The Problem
- Fresh backup bhi restore na ho to recovery fail ho sakti hai.
- High latency ya error-budget burn users ko impact karta hai.

## 2. My Decision & Why
- Maine backup metadata + checksum + restore-test flag validate karna चुना.
- Availability, p99 latency aur burn rate ko separate check rakha.

## 3. How It Works in Code
- `dr-backup/dr_verifier.py`: age/RPO, SHA-256, size aur restore flag check karta hai.
- `observability/slo_guardrail.py`: supplied SLO values evaluate karta hai.
- `.github/workflows/backup-dr-verification.yml`: readiness checks; actual restore nahi chalata.

## 4. Interview Cross-Question Shield
- Report galat ho sakti hai; provenance aur real restore drill separately verify karunga.
- Live telemetry ke bina SLO script production monitoring ka replacement nahi hai.
