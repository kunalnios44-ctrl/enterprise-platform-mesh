# ADR-023: Versioned API Contracts and Predictable Errors

- **Status:** Proposed
- **Decision scope:** Payment Core HTTP request boundary and future API consistency.

## Context

Clients need stable routes, validation rules, and error semantics to handle failures safely. If malformed input, authentication failure, and policy rejection are indistinguishable, clients cannot make reliable retry or remediation decisions.

## Decision

Expose externally consumed operations under explicit versioned routes, validate input before state changes, and return predictable HTTP status classes. Error responses should explain the category of failure without exposing secrets, stack traces, or internal implementation details.

## Implementation evidence

- `apps/payment-core/main.py`: exposes `POST /api/v1/pay`, validates the request model, checks API-key authentication and region policy, and uses an idempotency key.
- `apps/payment-core/test_payment.py`: covers successful requests, authentication rejection, invalid IBAN, amount bounds, region rejection, replay, concurrent same-key requests, and health behaviour.

This is evidence for the Payment Core prototype, not a repository-wide API standard.

## Consequences and failure modes

- Versioned routes make breaking changes explicit but require parallel support and a deprecation plan.
- Validation errors should be non-retryable until the request is corrected; transient infrastructure failures need a distinct treatment if introduced.
- Avoid returning internal exception text to clients.
- The current prototype's status codes and response shapes are local application behaviour, not a published external compatibility guarantee.

## Verification

Test each error class and assert both status code and response shape. Confirm authentication failures do not reach state-changing logic, and verify that logs do not contain credentials or sensitive request data.

## Non-goals

This ADR does not claim OpenAPI governance, a shared error schema across all services, API gateway enforcement, or a production compatibility SLA.
