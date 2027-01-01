# ADR-008: Actionable Guardrail Output and Traceability

- **Status:** Accepted
- **Decision scope:** Local/CI diagnostics and version-controlled operational decisions.

## Context

A generic failure message slows diagnosis and can cause automation to treat a policy rejection like a broken tool. Operational decisions also need a reviewable history. Console output alone, however, is not a durable audit system.

## Decision

Every guardrail should expose an actionable outcome that distinguishes:

- **Pass:** input was evaluated and no configured policy rule failed.
- **Policy violation:** input was evaluated and one or more rules failed.
- **Runtime/input error:** evaluation could not be completed reliably.

Write failure details to standard error and use stable exit codes where the CLI contract defines them. Keep policy rationale and operational guidance in version control. Correlate execution output with the exact commit and CI run.

## Implementation evidence

- `platform-guardrail/main.go`: prints distinct pass, policy-violation, and runtime-error messages and maps them to exit codes 0, 1, and 2.
- Python evaluators in `security/`, `infra/`, `dr-backup/`, and `observability/` emit named outcomes.
- `docs/runbook-guardrail-operations.md` and the ADR set preserve operational guidance and decisions.

## Consequences and failure modes

- Human-readable stderr is useful for CLI/CI diagnosis but is not structured central telemetry.
- Output may be lost when CI logs expire or are not retained; important evidence should be attached to a controlled run record.
- A dashboard or YAML file in the repository proves configuration exists, not that a live telemetry pipeline is receiving data.
- Avoid logging credentials, tokens, or sensitive payloads in diagnostic output.

## Verification

Exercise pass, policy-failure, and malformed-input paths. Confirm exit status and stderr content. For auditability, record the commit SHA and workflow URL alongside the result.

## Non-goals

This ADR does not claim immutable audit storage, central log aggregation, alert delivery, or live OpenTelemetry/Prometheus/Grafana integration.
