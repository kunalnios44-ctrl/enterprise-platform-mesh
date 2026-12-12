# ADR-008: Make Guardrail Decisions Explainable and Keep Operational Evidence Traceable

- **Status:** Accepted
- **Decision area:** Diagnostics, telemetry and audit trail

## Context

A blocked release is not actionable if the team cannot tell which rule failed, what input was evaluated or whether the check itself malfunctioned. Logs without context are hard to correlate; metrics without provenance can be misread; and a dashboard screenshot alone is not an audit record.

## Decision

Each guardrail should produce a concise, actionable reason for a rejection or evaluation error. Preserve the distinction between successful evaluation, policy violation and inability to evaluate. Where structured telemetry is emitted, include stable component/check identifiers and relevant correlation metadata while avoiding secrets and unnecessary personal data.

Version architectural decisions and operational procedures alongside the implementation. For operational incidents, retain the relevant workflow/run identifier, commit, component, observation time and sanitized diagnostic output. Do not claim an audit trail exists merely because a log line or dashboard configuration is present.

## Alternatives considered

- **Only emit “failed”:** rejected because it forces operators to reproduce the failure before they can triage it.
- **Log complete input payloads:** rejected because payloads can contain secrets or sensitive operational data.
- **Use dashboards as the sole record:** rejected because dashboards summarize signals and may not preserve the exact decision context.

## Consequences and trade-offs

More useful diagnostics improve triage and post-incident review. Structured evidence requires stable field names and careful redaction. Retention and access controls must be supplied by the environment that stores the logs; repository configuration alone cannot guarantee them.

## Repository evidence and boundary

Guardrail scripts print domain-specific status and violation messages. The `observability/` directory contains OpenTelemetry Collector, Prometheus and Grafana configuration. Those files define a possible telemetry setup; they do not prove that a collector is running or that metrics are being retained.

## Verification

Tests should assert exit status and key diagnostic content without overfitting to incidental wording. Review logs for credential leakage. For a real incident, verify timestamps, commit/run identifiers and retention in the actual logging backend.

## Revisit when

A central event schema or audit platform is adopted. Standardize fields and retention based on the backend and compliance requirements rather than inventing an unimplemented schema here.