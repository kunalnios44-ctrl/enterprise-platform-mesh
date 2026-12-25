# ADR-003: Disaster-Recovery and SLO Readiness Gates

- **Status:** Accepted
- **Scope:** Supplied backup reports and SLO measurements.

## Problem
- Backup age alone does not prove that data can be restored.
- Availability, latency, and error-budget regressions need explicit thresholds.

## Decision
Treat a backup as ready only when its status, age, checksum, non-zero size, and restore-test flag satisfy the supplied policy. Evaluate availability, p99 latency, and error-budget burn independently.

## Implementation
- `dr-backup/dr_verifier.py` validates backup metadata, RPO age, SHA-256 equality, and restore-test status.
- `observability/slo_guardrail.py` checks availability, p99 latency, and burn rate.
- `.github/workflows/backup-dr-verification.yml` provides repository readiness checks; it does not create backups or perform a restore.

## Trade-off & Failure Shield
- Report-based checks depend on the accuracy and provenance of supplied measurements.
- A green verifier cannot replace a real restore drill or live SLO telemetry.
