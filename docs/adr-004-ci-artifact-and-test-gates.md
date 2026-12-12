# ADR-004: Make Verification a Prerequisite for Packaging, Not a Substitute for It

- **Status:** Accepted
- **Decision area:** Continuous integration, tests and build outputs

## Context

A repository can contain useful tests and still ship an unverified artifact if packaging runs before checks complete, if test steps are skipped, or if a workflow reports success without exercising the relevant component. The pipeline must make ordering and evidence visible.

## Decision

Run relevant automated checks before treating an output as eligible for downstream use. Keep tests deterministic and independent of external network services wherever practical. Scope checks to the components changed, but retain a dependable baseline verification path for shared contracts. A skipped step must remain visibly skipped; it must not be represented as a pass.

Artifact packaging is permitted only after the checks required by that artifact's release contract have succeeded. The exact artifact, retention period, provenance and publication destination must be stated by the workflow that implements them. This ADR does not assume that every workflow currently packages or publishes an artifact.

## Alternatives considered

- **Package first, test later:** rejected because invalid outputs can escape before feedback arrives.
- **Require every optional integration test on every small change:** rejected because it increases noise and creates unnecessary external dependencies.
- **Treat workflow success as proof every check ran:** rejected because conditional steps may be skipped.

## Consequences and trade-offs

Contributors get earlier feedback and reviewers can trace why a build was accepted. Path filters and conditional steps need careful maintenance; a missing path can silently omit a check. Workflow summaries should identify executed, failed and skipped steps distinctly.

## Repository evidence and implementation boundary

The main workflow is `.github/workflows/verify.yml`; the Payment Core has a dedicated workflow at `.github/workflows/payment-core-devsecops.yml`. The repository also has manually dispatched security, DR, container/GitOps and multi-cloud/observability workflows. The presence of these workflows does not imply that all checks run on every push or that a release artifact is automatically published.

## Verification

For each workflow, inspect trigger conditions, path filters, job dependencies, `if:` expressions, artifact upload steps and the final job conclusion. Add tests for the component being changed. When reporting a green run, link the run and state which checks actually executed.

## Revisit when

The project introduces a formal release artifact or a new deployment target. Define its required checks and provenance before enabling automatic publication.