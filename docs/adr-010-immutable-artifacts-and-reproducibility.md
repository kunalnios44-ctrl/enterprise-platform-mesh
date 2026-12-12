# ADR-010: Identify Build Outputs Immutably and Make Verification Reproducible

- **Status:** Accepted
- **Decision area:** Build identity and reproducible evidence

## Context

A tag such as `:latest` is a moving pointer. A later pull may retrieve different bytes from those reviewed earlier. Similarly, unpinned or loosely controlled build inputs can make two builds from the same source behave differently. This weakens incident investigation and makes it difficult to prove what was deployed.

## Decision

Use immutable identifiers, such as container image digests, when a release or deployment needs to refer to exact image bytes. Keep source commit, build workflow run and artifact identity together in release evidence. Prefer explicit dependency versions and deterministic test inputs. Produce release outputs only after the checks required by the release contract pass.

Reproducibility is a goal that must be measured against the build toolchain and dependencies; it is not guaranteed merely by storing a lockfile or using a digest. Where byte-for-byte reproducibility is not available, record the inputs and provenance needed to explain the build.

## Alternatives considered

- **Use mutable tags as release identity:** rejected because tags can move.
- **Rebuild during rollback:** rejected as the preferred recovery method because it may not recreate the exact prior bytes.
- **Claim reproducibility from a successful CI run:** rejected because a successful run proves only that its executed steps passed.

## Consequences and trade-offs

Immutable references improve traceability and rollback confidence. They require digest updates and artifact retention. Pinning can slow routine upgrades, so dependency changes should be deliberate and reviewed.

## Repository evidence and boundary

The security policy evaluator checks that a supplied image reference contains an `@sha256:` digest. The repository includes Docker build configuration for Payment Core and supply-chain policy YAML. The manual Container/GitOps workflow does not currently prove that an image has been signed, published and deployed.

## Verification

Check that release records link source SHA, workflow run and digest. Test rejection of mutable image references. If reproducible builds are claimed, compare independently produced artifacts and document the toolchain and environment.

## Revisit when

A registry and release pipeline are formally adopted. Define retention, provenance attestations, digest promotion and signature verification as executable workflow steps.