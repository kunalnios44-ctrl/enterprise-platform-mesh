# ADR-009: Federated Authentication and Secret Handling

- **Status:** Accepted
- **Scope:** CI identity configuration and application credential boundaries.

## Problem
- Long-lived credentials increase exposure if leaked.
- Missing or invalid required credentials must not silently weaken authentication.

## Decision
Prefer short-lived OIDC federation for supported automation. Require explicit credentials where an application currently uses a static secret, and fail closed when they are absent or invalid.

## Implementation
- `.github/workflows/ci-zero-trust-gate.yml` requests `id-token: write` and checks for the OIDC request context.
- `security/oidc-rbac-guardrails.yaml` records identity/RBAC guardrail configuration.
- `apps/payment-core/main.py` requires `PAYMENT_API_KEY` at startup and validates the request key.

## Trade-off & Failure Shield
- OIDC workflow permissions alone do not establish a cloud trust relationship; provider configuration is still required.
- The Payment Core API-key example is not described as secretless; rotate and store its key outside source control.
