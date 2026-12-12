# ADR-013: Keep Dependencies Intentional, Reviewable and Maintained

- **Status:** Accepted
- **Decision area:** Dependency management and maintenance risk

## Context

Every third-party library, action, base image and tool adds code that must be trusted and maintained. An unnecessary dependency expands the attack surface; an unreviewed version change can introduce vulnerabilities or break builds. On the other hand, avoiding all dependencies can lead to fragile home-grown implementations.

## Decision

Add a dependency only when it solves a concrete requirement that cannot reasonably be met by the existing standard library or an already approved project dependency. Pin or constrain versions using the ecosystem's supported mechanism. Review release notes and security advisories for meaningful upgrades. Keep automated dependency and container scanning in the verification process where configured.

GitHub Actions and container base images are dependencies too. Prefer maintained upstream actions and deliberate version updates. Do not treat a scanner's absence of findings as proof that a dependency is safe.

## Alternatives considered

- **Add a package for every small helper:** rejected because maintenance cost compounds.
- **Never upgrade pinned versions:** rejected because old versions accumulate known defects and become unsupported.
- **Upgrade everything automatically without review:** rejected because compatibility and supply-chain changes need context.

## Consequences and trade-offs

A smaller dependency surface is easier to audit, but upgrades still require regular attention. Pinning improves repeatability while creating an explicit maintenance task. Security scanners can produce false positives and false negatives; findings require triage.

## Repository evidence and boundary

The repository uses Go modules under `platform-guardrail/`, Python requirements for the Payment Core, GitHub Actions and Dockerfiles. The Payment Core workflow includes dependency/security checks. This ADR does not claim that every dependency is currently pinned to an immutable digest or free of vulnerabilities.

## Verification

Review dependency manifests and lockfiles where applicable, action versions, container base images and scanner output. For upgrades, run the relevant unit tests and build checks. Record justified exceptions and their expiry.

## Revisit when

A dependency policy tool, automated update bot or software bill of materials is introduced. Document the exact format, ownership and enforcement rather than claiming an inventory that is not generated.