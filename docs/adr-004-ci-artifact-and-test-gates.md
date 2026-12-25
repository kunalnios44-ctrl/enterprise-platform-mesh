# ADR-004: CI Verification Gates

- **Status:** Accepted
- **Scope:** Automated repository checks on supported workflows.

## Problem
- Broken guardrail code can reach later delivery steps without early feedback.
- Tests that depend on live services make CI slower and less repeatable.

## Decision
Run deterministic tests, static checks, and configuration validation before treating a change as verified. Keep workflow evidence distinct from deployment evidence.

## Implementation
- `.github/workflows/verify.yml` runs the main Go, Terraform, and repository checks.
- `platform-guardrail/`, `security/`, `infra/`, `dr-backup/`, `observability/`, and `platform/` contain the corresponding code and tests.
- Inspect each workflow run and job result; workflow definitions alone are not proof of a passing run.

## Trade-off & Failure Shield
- More gates increase CI time and require maintenance as tools evolve.
- Separate workflow runs prevent one successful pipeline from implying every manually triggered workflow passed.
