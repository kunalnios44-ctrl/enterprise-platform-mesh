# ADR-022: Database Integrity and Idempotent Processing

- **Status:** Proposed

## Context
Distributed clients and workers retry when responses are delayed or lost. A timeout does not tell a caller whether the original operation committed. Without durable deduplication and database constraints, a retry can create duplicate state changes.

## Decision
State-changing operations should define an idempotency key and its scope. Persist the key with the operation outcome and return the original outcome for a valid replay. Enforce critical invariants with database constraints and transactions, not application checks alone. Make state transitions explicit and reject illegal transitions. Set idempotency-record retention to cover the supported retry and replay window.

## Alternatives
Client-side retry discipline cannot guarantee uniqueness. In-memory deduplication disappears on restart and does not coordinate multiple instances. Exactly-once delivery is not assumed; the design aims for at-least-once delivery with idempotent effects.

## Consequences
Implementations need durable storage, concurrency-safe uniqueness and tests for simultaneous duplicates, timeout-after-commit and replay after restart.

## Evidence and limits
This ADR records an architectural requirement; it does not claim a production database or idempotency service is deployed by the repository workflows.

## Review triggers
Review when introducing a persistent state-changing API, queue consumer or transaction flow.