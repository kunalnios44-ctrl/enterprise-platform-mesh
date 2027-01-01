# ADR-016: Backward-Compatible Contract Evolution

- **Status:** Accepted
- **Decision scope:** Guardrail configuration and versioned Payment Core HTTP contract.

## Context

Clients, automation, and services are not always upgraded together. A field meaning change or an unannounced breaking request change can cause failures across independently deployed components.

## Decision

Prefer additive, unambiguous contract changes. Reject malformed or unsupported input at the boundary. When a breaking external API change is unavoidable, introduce a new versioned route and define a migration/deprecation window rather than silently changing the existing contract.

## Implementation evidence

- `platform-guardrail/main.go`: strict JSON decoding rejects unknown fields, missing/null required fields, and trailing JSON values.
- `apps/payment-core/main.py`: exposes the payment operation under `/api/v1/` and validates request fields with Pydantic.
- Related tests are in `platform-guardrail/main_test.go` and `apps/payment-core/test_payment.py`.

## Consequences and failure modes

- Strict input validation prevents ambiguous behaviour but may reject older clients that send extra fields; compatibility must be considered before rollout.
- Supporting multiple API versions increases maintenance and test cost.
- Additive changes are not automatically safe if a new field changes defaults, ordering, or business semantics.
- The repository does not contain a general database expand/contract migration framework or prove zero-downtime schema migration.

## Verification

For each contract change, test valid old requests, valid new requests, malformed input, and expected error responses. Document which versions remain supported and remove a version only after its deprecation criteria are met.

## Non-goals

This ADR does not claim a production migration orchestrator, rolling deployment strategy, or universal compatibility guarantee across every component.
