# ADR-022: Database Integrity and Idempotent Processing

- **Status:** Proposed
- **Scope:** Payment Core's SQLite persistence example and future state-changing services.

## Problem
- Clients may retry after a timeout even when the first request committed.
- In-memory deduplication cannot protect state across process restarts.

## Decision
Use a durable, uniquely constrained idempotency key for each operation. Return the stored outcome for a replay; do not assume exactly-once message delivery.

## Implementation
- `apps/payment-core/main.py` stores transactions in SQLite with `idempotency_key` as the primary key.
- The payment handler checks for an existing result and handles an integrity collision before returning.
- `apps/payment-core/test_payment.py` covers replay and concurrent same-key requests.

## Trade-off & Failure Shield
- The process-local lock serializes this prototype's transaction path; it is not a distributed lock for multiple hosts.
- SQLite persistence demonstrates the pattern but does not establish a production database, payment settlement, or bank integration.
