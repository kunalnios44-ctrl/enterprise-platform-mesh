# ADR-019: Least-Privilege Workflow and Kubernetes RBAC

- **Status:** Accepted
- **Decision scope:** Checked-in GitHub Actions permissions and Helm RBAC templates.

## Context

Broad CI tokens and cluster roles increase the impact of compromised jobs, mistakes, and misconfigured workloads. Permissions should be explicit, scoped, and reviewable.

## Decision

Grant each workflow and workload only the permissions required for its defined task. Keep repository read access separate from identity-token issuance, and prefer namespaced Kubernetes Roles over cluster-wide privileges when namespace scope is sufficient.

## Implementation evidence

- `.github/workflows/verify.yml`: declares `contents: read`.
- `.github/workflows/ci-zero-trust-gate.yml`: declares `contents: read` and `id-token: write`.
- `platform/charts/platform-gateway/templates/rbac.yaml`: conditionally renders a ServiceAccount, namespaced Role, and RoleBinding from chart values.
- `security/oidc-rbac-guardrails.yaml`: records related policy configuration.

## Consequences and failure modes

- A namespaced Role limits scope but cannot grant permissions that genuinely require cluster scope; such exceptions need explicit justification.
- Templated RBAC is only as restrictive as the values supplied to `.Values.rbac.rules`.
- Workflow-level permissions do not describe every third-party action's internal behaviour; pin and review actions and their requested access.
- A checked-in Role or workflow permission block does not prove the live cluster or repository has applied the intended policy.

## Verification

Render and inspect the Helm chart with the intended values. Review every RBAC verb/resource and workflow permission change. In a real cluster, verify the effective service-account permissions with Kubernetes authorization checks.

## Non-goals

This ADR does not claim a live cluster has applied these templates or that every workload in an external environment is least-privileged.
