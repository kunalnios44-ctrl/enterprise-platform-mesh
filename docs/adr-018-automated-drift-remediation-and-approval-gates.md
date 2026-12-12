# ADR-018: Separate Drift Detection from Drift Remediation

- **Status:** Accepted
- **Decision area:** Infrastructure drift and controlled automation

## Context

Detecting a difference between declared and actual state is relatively low risk. Automatically changing live infrastructure to remove that difference is not. The observed state may reflect an emergency fix, an external dependency or a deliberate exception. Blind remediation can destroy data or undo an operator's containment action.

## Decision

Treat detection, recommendation and mutation as separate stages. A drift report should identify the resource, expected state, observed state, observation time and evidence source. Automated remediation may proceed only for explicitly allow-listed, reversible actions with tested preconditions. High-impact or destructive changes require human approval and a fresh plan/review immediately before execution.

If the evidence is incomplete or stale, stop and request review. Record who or what approved a change and retain the resulting plan/apply evidence. Do not let a failed detection step fall through to a mutating step.

## Alternatives considered

- **Automatically reconcile every difference:** rejected because not every difference is accidental or safe to overwrite.
- **Never remediate automatically:** rejected as a universal rule because low-risk, reversible corrections can benefit from automation.
- **Approve once and reuse approval indefinitely:** rejected because state may change between review and execution.

## Consequences and trade-offs

This approach permits safe automation while preserving an approval boundary for consequential actions. It adds workflow complexity and may slow urgent remediation. Allow-lists need owners, tests and periodic review; they must not become a broad bypass.

## Repository evidence and boundary

`infra/plan_guardrail.py` evaluates supplied Terraform plan data for selected risk signals. Terraform modules and environment configurations are present. The current repository does not demonstrate a continuously running drift detector or an automated apply/remediation service.

## Verification

Test stale/missing evidence, destructive plan changes, threshold breaches and approval absence. Verify that a failed policy check prevents the mutating job from running. For any allow-listed action, test idempotency and recovery.

## Revisit when

A real drift detection or remediation controller is introduced. Define its state source, reconciliation interval, approval integration and emergency stop before enabling writes.