# ADR-022: Durable Idempotency for State-Changing Requests

- **Status:** Proposed
- **Decision scope:** Payment Core SQLite prototype and the design rule for future state-changing operations.

## Context

A client may retry after a timeout even though the first request committed. If the server processes the retry as a new operation, one logical request can create duplicate state. In-memory deduplication alone does not survive process restart.

## Decision

Use a durable unique idempotency key as the database-level duplicate barrier. For a replay of the same logical request, return the previously stored result rather than creating a second transaction. Do not promise exactly-once delivery; design for at-least-once requests with idempotent processing.

A production-grade contract should also bind the key to a request fingerprint and define behaviour when the same key is reused with a different payload. That stronger contract is not claimed by the current prototype.

## Implementation evidence

- `apps/payment-core/main.py`: stores transactions in SQLite with `idempotency_key` as the primary key and handles an integrity collision.
- `apps/payment-core/test_payment.py`: tests replay and concurrent requests using the same key.
- The prototype uses a process-local lock around its transaction path.

## Consequences and failure modes

- The unique constraint is the durable duplicate barrier within the database; the process-local lock is not a distributed lock.
- Reusing a key with a different payload needs explicit semantics; the current implementation should not be described as enforcing a request fingerprint.
- SQLite is suitable for this demonstration but does not establish multi-host production concurrency or payment settlement guarantees.
- Retention and expiry of idempotency records must be defined before production use.

## Verification

Test first request, exact replay, concurrent same-key requests, database restart persistence, and same-key/different-payload behaviour. Confirm only one durable transaction row exists for the accepted key.

## Non-goals

This ADR does not claim exactly-once messaging, distributed locking, ledger double-entry guarantees, bank integration, or production payment processing.
