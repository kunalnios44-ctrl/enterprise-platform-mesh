# ADR-003: Treat Recovery Readiness and Service Objectives as Separate Release Signals

- **Status:** Accepted
- **Decision area:** Resilience, recovery evidence and service health

## Context

A recent backup does not prove that it can be restored. A successful restore test does not prove that the service is currently meeting its availability or latency objectives. Combining these facts into one vague “healthy” flag hides materially different risks and can encourage a release decision based on incomplete evidence.

## Decision

Keep recovery readiness and live service health as distinct evaluations.

For a supplied backup report, check that the report is marked ready, its age is within the stated RPO, its size is non-zero, its expected and actual SHA-256 values match, and a restore test is explicitly reported as completed. For a supplied SLO sample, evaluate availability against its target, p99 latency against its limit, and error-budget burn rate against the configured threshold. A high burn rate should flag or freeze risky rollout progression according to the consuming process; the evaluator itself reports the condition.

A missing or malformed measurement is an evaluation error, not a healthy result. A policy breach is a completed evaluation with a negative outcome.

## Alternatives considered

- **Use backup age as the only recovery signal:** rejected because it says nothing about integrity or restoreability.
- **Treat a checksum match as proof of recovery:** rejected because integrity does not prove a successful restore.
- **Collapse SLO and DR into one score:** rejected because the signals have different owners, time horizons and remediation paths.

## Consequences and trade-offs

Operators receive more specific evidence and can identify whether the problem is freshness, integrity, restore testing or service performance. The cost is that teams must maintain meaningful thresholds and trustworthy input sources. A report field such as `restore_tested: true` is only as trustworthy as the process that produced it.

## Repository evidence and boundary

`dr-backup/dr_verifier.py` validates a report and compares age, RPO, size, checksums and the restore-test indicator. `observability/slo_guardrail.py` evaluates supplied availability, target SLO, p99 and burn-rate values. Neither script creates backups, executes a restore, scrapes telemetry or proves production service health.

## Verification

Test RPO just below, at and above the limit; zero-sized backups; mismatched and blank hashes; an untested restore; availability below target; latency above limit; and burn rate at the configured boundary. Keep sample data clearly labelled as test input.

## Revisit when

A real backup platform or telemetry backend becomes an authoritative source. Document freshness, provenance, sampling windows and failure behaviour before wiring it into promotion decisions.