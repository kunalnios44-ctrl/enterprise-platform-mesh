# ADR-020: Network Segmentation and Explicit Ingress

- **Status:** Proposed
- **Scope:** Network exposure checks and future workload network policy.

## Problem
- Broad CIDR rules can expose administrative or data-store ports.
- Identity controls alone do not restrict network reachability between workloads.

## Decision
Reject the broad-CIDR and sensitive-port combination represented in the Terraform plan evaluator. Adopt restrictive workload network policies only with an explicit dependency and exception inventory.

## Implementation
- `infra/plan_guardrail.py` flags `0.0.0.0/0` on ports 22, 3389, 5432, and 3306.
- `infra/test_plan_guardrail.py` verifies plan-evaluator policy behaviour.
- Review `deploy/k8s-guardrail.yaml` and cluster ingress requirements before adding NetworkPolicy resources; no default-deny NetworkPolicy is currently claimed.

## Trade-off & Failure Shield
- Narrow rules reduce exposure but can block legitimate service dependencies if the inventory is incomplete.
- Plan checks do not prove that live cloud networks or Kubernetes namespaces enforce segmentation.
