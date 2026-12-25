# ADR-008: Guardrail Output and Operational Traceability

- **Status:** Accepted
- **Scope:** Local and CI guardrail diagnostics.

## Problem
- A failed check is difficult to act on without a clear rule and reason.
- Configuration and policy decisions need a reviewable source of truth.

## Decision
Emit explicit pass, violation, or runtime-error messages and keep operational decisions in version-controlled documentation. Do not equate configuration files with live telemetry.

## Implementation
- `platform-guardrail/main.go` writes policy and runtime failures to standard error with distinct exit codes.
- Python evaluators under `security/`, `infra/`, `dr-backup/`, and `observability/` print named outcomes.
- `docs/runbook-guardrail-operations.md` and this ADR set record operational guidance and decision context.

## Trade-off & Failure Shield
- Human-readable output is easy to inspect but is not a centralized immutable audit log.
- Correlate messages with the exact commit and Actions run; do not infer live observability from checked-in dashboards alone.
