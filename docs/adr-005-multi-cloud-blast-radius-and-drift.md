# ADR-005: Review Infrastructure Plans for Blast Radius Before Applying Them

- **Status:** Accepted
- **Decision area:** Infrastructure change safety

## Context

Infrastructure plans can include destructive replacements, broad network exposure or removal of encryption controls. In multi-environment or multi-provider repositories, a syntactically valid plan is not necessarily a safe plan. Reviewers need a repeatable way to surface high-impact changes before an apply operation.

## Decision

Evaluate a Terraform plan representation before applying high-impact changes. Count planned deletions and compare the count with an explicit `max_deletes` threshold. Flag resources whose supplied planned attributes indicate public access, disabled encryption, or unrestricted ingress on selected sensitive ports. Treat missing or malformed plan data as an evaluation error.

The guardrail is a review aid and policy check, not an autonomous Terraform apply engine. Thresholds must be selected for the environment and resource class; a single universal deletion limit is not assumed to be safe everywhere.

## Alternatives considered

- **Rely only on human plan review:** rejected as the sole control because reviewers can miss repeated or machine-detectable patterns.
- **Block every deletion:** rejected because planned deletion is sometimes legitimate and controlled.
- **Automatically apply a “fixed” plan:** rejected because changing infrastructure intent without review can create a larger incident.

## Consequences and trade-offs

Risky changes become more visible before apply, but the evaluator can only reason about fields present in the supplied plan representation. Provider-specific unknown values, indirect exposure and dependencies may not be represented by this small policy. The result must not be marketed as a complete cloud security assessment.

## Repository evidence and boundary

`infra/plan_guardrail.py` validates a JSON object containing `max_deletes` and `resource_changes`, then checks deletion count, `public_access`, `encrypted` and selected `cidr_block/from_port` combinations. Terraform definitions live under `infra/` and `deploy/terraform/`. The script does not run `terraform plan`, inspect live cloud accounts or apply changes.

## Verification

Test deletion count at and over the threshold, public access, encryption false, sensitive ports exposed to `0.0.0.0/0`, empty change lists and malformed resource entries. Preserve the plan file and review record when using the check in a real change process.

## Revisit when

The guardrail consumes real Terraform JSON output or supports additional providers/resources. Update field mapping and tests against representative plan fixtures before expanding the policy.