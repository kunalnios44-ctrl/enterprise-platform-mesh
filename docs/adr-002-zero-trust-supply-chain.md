# ADR-002: Verify Workload Identity and Container Provenance Before Delivery

- **Status:** Accepted
- **Decision area:** Software supply-chain trust and delivery controls

## Context

A container image can be built successfully and still be unsafe to deploy. Mutable tags can point to different bytes over time; scanner output can be ignored; and credentials with broad, long-lived permissions can turn a pipeline compromise into a cloud or cluster compromise. A delivery design therefore needs to make identity, artifact identity and security evidence explicit.

## Decision

The intended delivery baseline is to:
1. Prefer federated OIDC identity and short-lived credentials over stored long-lived cloud credentials where the provider and workflow support it.
2. Run source and image security checks, including the repository's configured Semgrep and Trivy scans, and treat findings according to an explicit severity policy.
3. Identify deployable images by immutable digest rather than relying on a mutable tag alone.
4. Verify signatures/provenance with Cosign where a signed artifact is part of the release contract.
5. Keep the trust decision close to the deployment boundary; a successful build alone is not proof of a trusted artifact.

## Alternatives considered

- **Trust registry tags:** rejected because tags are mutable references.
- **Use static credentials for convenience:** rejected as the default because their lifetime and reuse increase exposure.
- **Scan only after deployment:** rejected because it discovers known risks too late to act as a preventive gate.
- **Treat scanner installation as a security pass:** rejected; tool availability is not evidence that an artifact passed a scan.

## Consequences and trade-offs

This approach improves traceability and reduces credential exposure, but introduces maintenance for OIDC trust relationships, signing identities, scanner policies and digest updates. Security findings may intentionally block a run and require triage rather than suppression. Emergency exceptions, if ever introduced, need a named approver, scope, expiry and audit record.

## Repository evidence and implementation boundary

`security/policy-gate.py` evaluates supplied evidence fields for OIDC, least privilege, Semgrep/Trivy counts, image digest and a Cosign verification flag. Kubernetes and supply-chain policy YAML also live under `security/`. These files express policy and validation logic; the Python gate does not itself authenticate to a cloud provider, scan an image, or cryptographically verify a registry artifact. The manual Container/GitOps workflow currently checks tooling/readiness and must not be described as having signed and published an image.

## Verification

Test missing and wrongly typed evidence, positive and negative scan counts, mutable image references, and missing signature evidence. Workflow logs must show the actual scanner/signature command and its result before a release is described as verified.

## Revisit when

The repository adopts a concrete registry, signing identity, provenance format or deployment controller. Record the exact trust roots and verification command at that point.