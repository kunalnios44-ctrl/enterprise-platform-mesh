# ADR-012: Bound Inputs and Work at System Boundaries

- **Status:** Accepted
- **Decision area:** Capacity protection and overload behaviour

## Context

A malformed or unusually large request can consume memory and CPU before a policy check reaches its core logic. Retry storms and unbounded queues can amplify a small downstream slowdown into a broader outage. A guardrail should reject work it cannot safely process rather than accepting arbitrary input.

## Decision

Apply explicit bounds at trust boundaries. JSON-consuming tools should enforce the documented 1 MiB limit where implemented, validate numeric types and ranges, and reject invalid data before evaluation. Distinguish booleans from integers in Python where the language treats `bool` as an integer subtype. Service-facing components should define request, concurrency, queue and timeout limits appropriate to their actual runtime.

Do not add speculative limits to a component without understanding its workload. Backpressure should be explicit: reject, defer or shed work with a clear signal rather than silently accumulating unbounded work.

## Alternatives considered

- **Accept arbitrary payload sizes:** rejected because memory and parsing cost become attacker-controlled.
- **Silently truncate oversized input:** rejected because truncated policy input can be misinterpreted.
- **Use one global capacity number for all services:** rejected because resource profiles differ.

## Consequences and trade-offs

Early rejection makes resource use more predictable and protects downstream evaluators. Limits can reject legitimate large requests if chosen poorly, so each limit needs an owner, rationale and tests. Input bounds do not replace runtime resource limits or load testing.

## Repository evidence and boundary

The Go platform guardrail uses a bounded file reader with a 1 MiB maximum. Several Python CLI checks reject stdin payloads larger than 1 MiB and validate field types/ranges. These controls do not establish production queue limits, autoscaling behaviour or backpressure across services.

## Verification

Test payload sizes immediately below, at and above the configured bound, negative and extreme numeric values, booleans in integer fields, empty input and cancellation/error paths. For deployed services, load-test concurrency and downstream saturation separately.

## Revisit when

A component begins processing larger legitimate payloads or is exposed to sustained traffic. Reassess bounds with measured memory/latency data and document overload semantics.