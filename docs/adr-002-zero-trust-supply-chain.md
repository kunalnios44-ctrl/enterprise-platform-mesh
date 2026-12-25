# ADR-002: Zero-Trust Supply-Chain Checks

- **Status:** Accepted
- **Scope:** Repository security policy evaluation and CI checks.

## Problem
- Unverified images and vulnerable dependencies can enter delivery workflows.
- Static credentials and mutable image tags weaken supply-chain assurance.

## Decision
Evaluate OIDC readiness, least-privilege settings, Semgrep/Trivy findings, Cosign verification, and immutable image references before treating a supplied policy payload as compliant.

## Implementation
- `security/policy-gate.py` validates those fields and rejects non-digest image references.
- `security/` contains the related policy and attestation YAML files.
- `.github/workflows/ci-zero-trust-gate.yml` defines manual Semgrep, Trivy, Terraform, Helm, and OIDC-context checks.

## Trade-off & Failure Shield
- External identity, registry signing, and deployment enforcement still require provider-side integration.
- A passing payload evaluator is not proof of a signed image or a live OIDC trust relationship.
