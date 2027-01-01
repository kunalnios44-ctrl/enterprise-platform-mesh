# ADR-001: Strict Guardrail Input and Exit-Code Contract

- **Status:** Accepted
- **Decision scope:** `platform-guardrail` configuration input and process outcome.

## Context

A policy tool must never interpret malformed, incomplete, or ambiguous input as a compliant configuration. Unbounded reads also create avoidable resource risk in CI and local execution. Callers need to distinguish a policy rejection from a tool failure so automation can respond correctly.

## Decision

Use a bounded, strict JSON contract and three stable process outcomes:

| Exit code | Meaning | Caller action |
|---|---|---|
| `0` | Valid configuration; no policy violations | Continue |
| `1` | Input parsed; one or more policy rules failed | Block and review policy findings |
| `2` | Input, file, timeout, or runtime error | Treat result as unevaluable; fail closed |

Reject unknown fields, missing or null required fields, malformed JSON, trailing JSON values, empty files, non-regular files, and files larger than 1 MiB. Apply a two-second execution context to the command.

## Implementation evidence

- `platform-guardrail/main.go`: bounded file read, strict decoder, required-field checks, policy evaluation, and exit-code mapping.
- `platform-guardrail/main_test.go`: malformed, empty, unknown, missing, null, trailing, oversized, cancelled-context, and policy-boundary cases.
- `.github/workflows/verify.yml`: runs Go race tests, vet, and build.

The policy currently checks supported environment values, non-empty region, non-negative replicas, least privilege, and production replica/DR flags.

## Consequences and failure modes

- Strict decoding makes contract drift visible but requires clients to coordinate schema changes.
- A missing or invalid field is a runtime/input error, not a policy violation; do not collapse exit codes.
- The region is checked for non-emptiness, not against a cloud-provider region catalogue.
- The `dr_verified` field is an asserted input; this CLI does not independently test recovery.

## Verification

Run `go test -race ./...`, `go vet ./...`, and `go build ./...` from `platform-guardrail/`. Test each exit class separately.

## Non-goals

This command is not a cloud admission controller, configuration-signing system, or proof that a production environment meets the declared values.
