# ADR-019: Least-Privilege IAM and Kubernetes RBAC

- **Status:** Accepted
- **Scope:** Checked-in workflow permissions and Kubernetes role templates.

## Problem
- Broad workflow or workload permissions expand the impact of mistakes.
- Shared administrative roles make access difficult to review.

## Decision
Grant only the permissions needed for each workflow or workload. Keep read-only verification separate from operations that require mutation or elevated access.

## Implementation
- `.github/workflows/ci-zero-trust-gate.yml` declares repository read and OIDC token permissions at workflow scope.
- `platform/charts/platform-gateway/templates/rbac.yaml` renders a namespaced Role and RoleBinding from chart values.
- `security/oidc-rbac-guardrails.yaml` records related policy configuration.

## Trade-off & Failure Shield
- Tighter permissions can break workflows when a new action genuinely needs access; review each permission change.
- A Helm template is configuration, not proof that a cluster has applied or enforced the resulting RBAC.
