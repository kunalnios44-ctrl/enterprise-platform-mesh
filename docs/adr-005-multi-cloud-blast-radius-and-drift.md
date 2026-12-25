# ADR-005: Infrastructure Plan Blast-Radius Guardrails

- **Status:** Accepted
- **Scope:** Evaluation of supplied Terraform plan data.

## Problem
- Infrastructure changes can delete too many resources in one apply.
- Public exposure, disabled encryption, and broad access to sensitive ports increase risk.

## Decision
Evaluate plan changes before apply, enforce a configured deletion ceiling, and flag the specific exposure and encryption conditions represented in the plan payload.

## Implementation
- `infra/plan_guardrail.py` validates plan JSON and checks `max_deletes`, public access, encryption, and selected sensitive-port CIDRs.
- `infra/test_plan_guardrail.py` covers evaluator behaviour.
- Terraform configuration lives under `infra/` and `deploy/terraform/`; the evaluator does not itself run Terraform apply.

## Trade-off & Failure Shield
- The evaluator only detects fields and patterns represented in its input schema.
- Review the plan and policy output before apply; this is not automatic live-cloud drift remediation.
