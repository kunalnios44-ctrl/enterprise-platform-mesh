# ADR-009: Federated CI Identity and Explicit Secret Boundaries

- **Status:** Accepted
- **Decision scope:** GitHub Actions identity configuration and Payment Core credential handling.

## Context

Long-lived credentials can be copied, leaked, and reused outside their intended workflow. Missing credentials must not silently disable authentication. At the same time, enabling OIDC permissions in a workflow is not equivalent to configuring a trusted cloud identity relationship.

## Decision

Prefer short-lived OIDC federation for CI integrations that support it. Grant only the token and repository permissions required by the workflow. For components that still use an API key, require it explicitly and reject missing or invalid values; do not describe that component as secretless.

## Implementation evidence

- `.github/workflows/ci-zero-trust-gate.yml`: declares `contents: read` and `id-token: write`, then checks whether the OIDC request context is present.
- `security/oidc-rbac-guardrails.yaml`: records related identity/RBAC policy configuration.
- `apps/payment-core/main.py`: requires `PAYMENT_API_KEY` and validates the request key.

## Consequences and failure modes

- OIDC context availability is only a prerequisite. Provider-side trust policy, audience/subject restrictions, and successful token exchange must also be configured and verified.
- A static API key remains a long-lived secret unless rotated or replaced; store it outside source control and restrict access.
- Fail closed when required credentials are absent or invalid, but avoid printing secret values in errors.
- Least privilege can cause a workflow to fail when a newly added step needs permissions; changes should be justified and reviewed.

## Verification

Inspect effective workflow permissions and the provider trust configuration. Test missing, invalid, and valid application credentials without exposing secret values. Confirm the actual identity used by a real integration before claiming federation works.

## Non-goals

This repository does not claim a completed cloud OIDC trust setup or a secretless Payment Core API.
