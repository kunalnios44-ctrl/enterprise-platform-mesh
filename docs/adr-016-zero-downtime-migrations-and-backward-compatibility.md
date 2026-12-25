# ADR-016: Backward-Compatible Contract Evolution

- **Status:** Accepted
- **Scope:** Guardrail input schemas and versioned application APIs.

## Problem
- Clients and services may be upgraded at different times.
- Silent changes to field meaning or accepted input can break automation.

## Decision
Prefer additive contract changes, reject invalid or ambiguous inputs explicitly, and version externally consumed APIs when a breaking change is unavoidable.

## Implementation
- `platform-guardrail/main.go` uses strict JSON decoding and rejects unknown fields and trailing JSON.
- `apps/payment-core/main.py` exposes the payment route under `/api/v1/` and validates request fields with Pydantic.
- Update the matching tests and documentation whenever a supported request or configuration contract changes.

## Trade-off & Failure Shield
- Strict validation can reject older clients that send unknown fields; compatibility must be planned before rollout.
- The repository contains no general zero-downtime database migration framework; do not claim one is implemented.
