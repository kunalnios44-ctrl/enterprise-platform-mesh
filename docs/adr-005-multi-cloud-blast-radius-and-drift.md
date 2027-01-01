# ADR-005: Terraform Plan Blast-Radius Guardrails

- **Status:** Accepted
- **Decision scope:** Static evaluation of supplied Terraform plan JSON.

## Context

A single infrastructure change can remove many resources or expose sensitive services. These risks should be visible before an operator applies a plan. The policy evaluator must also be clear about which plan attributes it understands.

## Decision

Evaluate the supplied plan before apply and fail when:

- the number of resource changes containing a `delete` action exceeds `max_deletes`;
- a resource's supplied `after.public_access` value is true;
- a resource's supplied `after.encrypted` value is false; or
- `0.0.0.0/0` is paired with a configured sensitive port: 22, 3389, 5432, or 3306.

Reject malformed plan structures and invalid deletion ceilings as input errors. Do not silently interpret an invalid payload as safe.

## Implementation evidence

- `infra/plan_guardrail.py`: validates the input shape and evaluates deletion count, public access, encryption, and selected CIDR/port combinations.
- `infra/test_plan_guardrail.py`: covers safe plan, policy violation, and malformed-input outcomes.
- Terraform source is held under `infra/` and `deploy/terraform/`; the evaluator consumes structured plan data and does not execute `terraform apply`.

## Consequences and failure modes

- The evaluator detects only attributes represented in its input schema. Missing or differently named provider attributes may escape these checks.
- A delete-and-recreate action containing `delete` is counted as a deletion; this is intentionally conservative.
- The current sensitive-port rule checks an exact CIDR string and selected ports; it is not a complete network exposure analyser.
- A passing plan evaluation does not prove that the applied infrastructure matches the plan or that live drift is absent.

## Verification

Test each policy condition independently, including a deletion count at and above the configured ceiling. Review the actual Terraform plan and policy output together before apply.

## Non-goals

This component does not provision infrastructure, enforce cloud policy at the provider, automatically remediate drift, or guarantee safety for every Terraform resource type.
