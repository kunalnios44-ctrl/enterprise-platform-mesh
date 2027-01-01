# ADR-002: Zero-Trust Supply-Chain Policy Gate

- **Status:** Accepted
- **Decision scope:** Structured security-policy evaluation and CI readiness checks.

## Context

A build can be compromised by vulnerable dependencies, untrusted container images, mutable tags, or over-privileged automation. A policy gate should make these conditions explicit before a change is treated as ready.

## Decision

Evaluate a supplied policy payload against these minimum conditions:

1. OIDC-based authentication is declared enabled.
2. IAM/RBAC is declared least-privileged.
3. Semgrep critical findings equal zero.
4. Trivy high/critical findings equal zero.
5. The image reference is pinned with an immutable `@sha256:` digest.
6. Cosign verification is declared successful.

Malformed payloads are unevaluable and return a runtime-error outcome; policy violations return a distinct non-zero outcome. Do not treat a missing field as a passing default.

## Implementation evidence

- `security/policy-gate.py`: validates required fields and strict boolean/integer types, applies the policy, and returns pass, violation, or runtime-error exit codes.
- `security/`: contains related policy and attestation configuration.
- `.github/workflows/ci-zero-trust-gate.yml`: defines manual Semgrep, Trivy, Terraform, Helm, and OIDC-context checks.

## Consequences and failure modes

- Digest pinning improves artifact immutability but does not establish who built the image.
- A `cosign_verified` boolean is an assertion supplied to the evaluator; the evaluator does not itself fetch an image or verify a signature.
- An available GitHub OIDC request context does not prove that a cloud trust relationship is configured or that a token was exchanged successfully.
- Scanner results are only as complete and current as the scan inputs, tool versions, and configured rules.

## Verification

Test missing/wrongly typed fields, each individual policy violation, and a fully compliant payload. Inspect the exact Actions run and job output before claiming a scan passed.

## Non-goals

This gate does not itself sign, publish, deploy, or attest an image, nor does it configure external registry or cloud identity trust.
