# ADR-019: Least-Privilege IAM and Kubernetes RBAC

## 1. The Problem
- Broad workflow permissions ka misuse impact badha deta hai.
- Shared admin roles access review ko difficult banate hain.

## 2. My Decision & Why
- Maine workflow aur workload ko minimum required permissions dena चुना.
- Read-only verification ko elevated mutation access se separate rakha.

## 3. How It Works in Code
- `.github/workflows/ci-zero-trust-gate.yml`: repository read + OIDC token permissions.
- `platform/charts/platform-gateway/templates/rbac.yaml`: namespaced Role/RoleBinding.
- `security/oidc-rbac-guardrails.yaml`: related policy configuration.

## 4. Interview Cross-Question Shield
- New permission chahiye ho to exact action aur scope review karke add karunga.
- Helm template applied cluster RBAC ka proof nahi; deployment state verify karni hogi.
