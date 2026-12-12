# ADR-006: Keep Guardrail Evaluation Deterministic and Failure-Bounded

- **Status:** Accepted
- **Decision area:** Fault isolation and repeatable policy evaluation

## Context

A policy check that depends on hidden state, network timing or mutable external services is difficult to reproduce. Worse, a parser error or timeout can be mistaken for a policy pass if error handling is loose. Independent guardrails should fail locally and report what they could not evaluate without changing unrelated state.

## Decision

Keep each policy evaluator focused on a defined input and a bounded evaluation. Validate the payload before applying policy rules. Reject malformed and oversized input rather than silently substituting defaults. Use the shared exit-code meanings from ADR-001 where implemented. Keep read-only evaluation separate from actions that mutate cloud, cluster or application state.

A guardrail must not convert an exception, missing field, timeout or unavailable dependency into a pass. If a check cannot establish its result, it must return an evaluation error or an explicit unavailable state defined by its caller.

## Alternatives considered

- **One large cross-domain evaluator:** rejected because failures in one domain would make unrelated checks harder to isolate.
- **Silent defaults for missing values:** rejected because they turn unknown state into assumed-safe state.
- **Automatic remediation inside every evaluator:** rejected because evaluation and mutation have different permissions and failure modes.

## Consequences and trade-offs

Small evaluators are easier to test and rerun. The trade-off is that orchestration and correlation are left to the CI or operator layer. Repeated inputs should produce the same result, subject to explicitly supplied values; time-dependent measurements must carry their observation time.

## Repository evidence and boundary

The repository has separate Go and Python guardrail programs under `platform-guardrail/`, `security/`, `infra/`, `dr-backup/`, `observability/` and `platform/`. Several consume JSON from stdin; the Go configuration checker reads a bounded file. This architecture does not establish distributed transactions or shared runtime state across these tools.

## Verification

Use fixed fixtures and test repeated evaluations, malformed inputs, boundary values and failure paths. Confirm that a rejected input does not cause external mutation. Review any new network call or write operation as a change to this decision.

## Revisit when

A shared orchestrator is introduced. Define timeout budgets, retry rules, partial-result semantics and ownership of state before coupling evaluators.