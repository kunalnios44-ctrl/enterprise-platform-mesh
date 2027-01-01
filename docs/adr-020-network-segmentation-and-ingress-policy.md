# ADR-020: Network Exposure Checks and Workload Segmentation

- **Status:** Proposed
- **Decision scope:** Terraform-plan exposure checks and future Kubernetes workload policy.

## Context

Identity checks do not prevent unwanted network reachability. Broad ingress rules can expose administrative or database ports, while overly restrictive policies can break legitimate service dependencies.

## Decision

Keep the existing static plan check for the exact broad-CIDR/sensitive-port combinations it understands. For workload-level segmentation, adopt default-deny ingress/egress only after documenting required service-to-service flows, DNS, health checks, and operational exceptions.

Do not claim full network segmentation until policies are implemented, rendered, applied, and verified in the target environment.

## Current implementation evidence

- `infra/plan_guardrail.py`: flags `0.0.0.0/0` when paired with ports 22, 3389, 5432, or 3306.
- `infra/test_plan_guardrail.py`: verifies representative plan-evaluator pass and violation outcomes.
- `deploy/k8s-guardrail.yaml`: repository Kubernetes guardrail manifest.

No default-deny Kubernetes `NetworkPolicy` is claimed by this ADR.

## Consequences and failure modes

- The exact-string CIDR check does not normalize equivalent CIDR representations or analyse every provider-specific ingress structure.
- A plan evaluator cannot observe effective routes, security groups, firewall state, or cluster traffic after deployment.
- Default-deny without a complete dependency inventory can block DNS, probes, service calls, or recovery operations.

## Verification and next gate

Before promoting this proposal to Accepted: define workload flow requirements; add explicit NetworkPolicy resources; test rendered manifests; verify enforcement with live connectivity tests; document exceptions and rollback steps.

## Non-goals

This ADR does not claim a service mesh, zero-trust network, live firewall enforcement, or complete east-west traffic isolation.
