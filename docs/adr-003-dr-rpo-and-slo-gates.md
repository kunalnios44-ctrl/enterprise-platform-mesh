# ADR-003: Disaster-Recovery Evidence and SLO Readiness Gates

- **Status:** Accepted
- **Decision scope:** Evaluation of supplied backup metadata and service-level measurements.

## Context

A recent backup is not necessarily usable: it may be empty, corrupted, or never restored. Similarly, an availability target alone can hide latency or rapidly burning error budget. These signals should be checked independently.

## Decision

Treat a supplied backup report as ready only when all configured checks pass:

- status is `ready`;
- artifact size is greater than zero;
- backup age does not exceed the declared maximum RPO;
- expected and actual SHA-256 values match; and
- `restore_tested` is true.

Evaluate SLO availability, p99 latency, and error-budget burn as separate policy conditions. A failure in one dimension must not be hidden by success in another.

## Implementation evidence

- `dr-backup/dr_verifier.py`: validates report fields and evaluates status, size, age/RPO, checksum, and restore-test flag.
- `dr-backup/test_dr_verifier.py`: exercises report validation and readiness behaviour.
- `observability/slo_guardrail.py`: evaluates the supplied availability, p99 latency, and burn-rate values.
- `.github/workflows/backup-dr-verification.yml`: currently checks repository layout and Python syntax; it explicitly does not run a restore drill.

## Consequences and failure modes

- The verifier trusts the report's provenance. A matching checksum is meaningful only when the expected digest comes from a trusted source.
- A true `restore_tested` flag is reported evidence, not independent proof that this tool restored data.
- RPO is measured from the supplied age value; clock accuracy and report freshness remain upstream responsibilities.
- SLO results depend on the quality and time window of the supplied metrics.

## Verification

Test stale and fresh reports, zero-size artifacts, checksum mismatch, non-ready status, missing restore evidence, and each SLO threshold independently. Preserve the input report and evaluator output with the run evidence.

## Non-goals

This repository component does not schedule backups, create snapshots, restore a database, measure live service availability, or certify a disaster-recovery programme.
