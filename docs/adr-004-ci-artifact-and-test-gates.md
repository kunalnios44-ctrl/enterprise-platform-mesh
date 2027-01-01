# ADR-004: CI Verification and Evidence Boundaries

- **Status:** Accepted
- **Decision scope:** Repository automation and interpretation of verification results.

## Context

A workflow file describes intended automation; it does not prove that a run succeeded. A green job also proves only the checks that actually ran against the exact commit. The repository needs repeatable checks without overstating what CI establishes.

## Decision

Use deterministic tests, static analysis, and configuration validation as pre-merge evidence. Keep each workflow's scope explicit and associate every result with its commit SHA, workflow run, job, and conclusion.

The main CI workflow is the baseline for Go guardrail tests, vet/build, Terraform formatting/init/validation, conditional eBPF compilation, and Kubernetes manifest presence. Focused workflows remain separate; a successful main CI run must not be represented as success of every manual workflow.

## Implementation evidence

- `.github/workflows/verify.yml`: push/PR workflow with read-only repository permission and concurrency cancellation.
- `.github/workflows/ci-zero-trust-gate.yml`: manual security/configuration checks.
- `.github/workflows/backup-dr-verification.yml`: manual repository-layout and syntax checks.
- Additional workflow definitions cover Payment Core and container/GitOps and multi-cloud/observability checks.

## Consequences and failure modes

- Separate workflows make scope easier to understand but require checking multiple run records.
- Conditional steps may be skipped; a successful job does not prove a skipped check passed.
- Tool versions and external actions can change, so reproducibility depends on pinned or reviewed dependencies.
- A CI pass is not a deployment, runtime, security certification, or production-readiness claim.

## Verification

For a claim, inspect the run's head SHA, event, job conclusions, and relevant step outcomes. Re-run the required workflow after changing its inputs or implementation. Do not use a badge alone as the evidence record.

## Non-goals

CI does not replace code review, threat modelling, operational drills, or post-deployment monitoring.
