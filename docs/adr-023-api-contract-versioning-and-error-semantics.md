# ADR-023: Versioned API Contracts and Error Semantics

- **Status:** Proposed
- **Scope:** HTTP API request validation and compatibility boundaries.

## Problem
- Server and client releases may not happen together.
- Unstable errors and implicit schema changes make client behaviour brittle.

## Decision
Expose explicit versioned routes, validate request data at the boundary, and return predictable HTTP errors without leaking internal implementation details.

## Implementation
- `apps/payment-core/main.py` mounts the payment operation at `POST /api/v1/pay`.
- Pydantic `PaymentRequest` validates IBAN structure/checksum and amount bounds before processing.
- `apps/payment-core/test_payment.py` exercises authentication, validation, region rejection, replay, and health behaviour.

## Trade-off & Failure Shield
- Versioned routes add maintenance cost when multiple supported contracts coexist.
- This ADR describes the Payment Core example; it does not claim every repository endpoint follows a shared API specification.
