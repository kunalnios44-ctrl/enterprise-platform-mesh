# ADR-024: Service Indicators, Alert Quality and Runbook Ownership

- **Status:** Proposed

## Context
A dashboard provides visibility but does not guarantee that an outage will be detected or handled well. Useful operations require indicators that reflect user experience, alerts that identify actionable conditions and runbooks with clear ownership.

## Decision
Define service-level indicators from observable behavior, including availability, latency and errors where appropriate. Set objectives and alert thresholds with service owners rather than copying generic values. Prefer alerts tied to user impact or sustained error-budget consumption over noisy single-sample thresholds. Link actionable alerts to owned runbooks covering diagnosis, containment and escalation. Test alert routes and runbooks periodically.

## Alternatives
Alerting on every metric creates noise and encourages responders to ignore notifications. One universal SLO ignores service differences. Dashboards without ownership leave response responsibilities unclear.

## Consequences
Service owners must maintain indicator definitions, thresholds and runbooks together. A passing offline evaluator is not evidence that live monitoring is healthy.

## Evidence and limits
The repository includes SLO evaluation logic and observability configuration. Their presence does not prove production telemetry, alert routing, on-call ownership or runbook links are active and tested.

## Review triggers
Review after service changes, repeated alert noise or changes to SLOs and ownership.