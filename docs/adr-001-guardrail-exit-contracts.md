# ADR-001: A Stable Exit-Code Contract for Guardrail Commands

- **Status:** Accepted
- **Decision area:** CLI behaviour, CI integration and operator feedback

## Context

A guardrail is useful only when both a person and an automation system can understand its result. A single non-zero exit code does not tell a pipeline whether a policy was correctly evaluated and rejected, or whether the evaluator could not safely read its input. Retrying a malformed configuration as if it were a policy violation is misleading; treating a real policy violation as a runtime fault is equally unhelpful.

The repository contains independent Go and Python checks. They need a small shared contract without requiring a shared runtime or framework.

## Decision

Use three meanings consistently wherever a command implements this contract:

- **0 — pass:** input was accepted and the evaluated rules found no violation.
- **1 — policy rejection:** input was structurally valid, evaluation completed, and one or more rules were not met.
- **2 — evaluation error:** input was absent, malformed, oversized, had invalid types, or the command could not complete its evaluation.

Commands must write actionable diagnostics to stderr and reserve stdout for concise success output or machine-consumable output where applicable. JSON tools must validate their input before evaluating policy. The existing 1 MiB input bound is retained where implemented; it is not silently assumed for tools that do not currently enforce it.

## Alternatives considered

- **One generic non-zero code:** rejected because CI cannot reliably distinguish a policy block from a broken check.
- **Exceptions/stack traces as the interface:** rejected because callers would need language-specific parsing and messages would be unstable.
- **A shared external policy framework:** rejected for the current repository because the checks are intentionally small, standalone tools.

## Consequences and trade-offs

The contract makes shell pipelines and CI conditions predictable. It requires tests for all three outcomes and disciplined handling of errors. A caller must not interpret exit 2 as permission to bypass a guardrail. The contract does not make different policy domains identical; each domain still owns its rules and messages.

## Repository evidence and verification

The Go configuration guardrail in `platform-guardrail/main.go` returns 0, 1 or 2. Python evaluators including `security/policy-gate.py`, `infra/plan_guardrail.py`, `dr-backup/dr_verifier.py`, `observability/slo_guardrail.py` and `platform/rollout_guardrail.py` use the same broad convention. Their tests should cover pass, policy rejection, malformed input and boundary values.

## Revisit when

A machine-readable result format, multi-check aggregation or a new caller requires additional states. Any extension must preserve the existing meanings and document migration before changing callers.