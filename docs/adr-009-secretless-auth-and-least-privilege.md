# ADR-009: Federated Authentication and Secret Handling

## 1. The Problem
- Long-lived secret leak ho to unauthorized access mil sakta hai.
- Missing API key ko ignore karna authentication bypass bana sakta hai.

## 2. My Decision & Why
- Maine supported CI automation ke liye OIDC federation prefer ki.
- Payment API mein current API-key auth ko explicit rakha; missing key par fail closed.

## 3. How It Works in Code
- `.github/workflows/ci-zero-trust-gate.yml`: id-token permission aur OIDC context check.
- `security/oidc-rbac-guardrails.yaml`: identity/RBAC policy config.
- `apps/payment-core/main.py`: `PAYMENT_API_KEY` startup aur request validation.

## 4. Interview Cross-Question Shield
- OIDC permission alone trust establish nahi karti; cloud provider setup bhi chahiye.
- Payment API-key secret ko source control se bahar store aur rotate karunga.
