# ADR-001: Guardrail Input and Exit-Code Contract

- **Status:** Accepted
- **Scope:** Command-line guardrail checks that consume JSON input.

## Context

A CI job needs to know whether a check passed, found a policy violation, or could not evaluate the supplied data. Treating all three cases as the same failure makes automation difficult to diagnose and can hide malformed input behind an ordinary policy result.

## Decision

Guardrail commands use one exit-code contract:

- `0` — the input was valid and the requested check passed.
- `1` — the input was valid, but it violated a policy or readiness rule.
- `2` — the check could not be evaluated because the input was missing, malformed, out of bounds, or otherwise unusable.

JSON-consuming checks reject input larger than 1 MiB. Validators check required fields and types explicitly; in Python, booleans are not accepted where an integer is required.

## Repository evidence and boundary

`dr-backup/dr_verifier.py` implements the 1 MiB limit, validates the report fields and types, and returns the three outcomes above. This ADR defines the contract for other guardrails too; it does not claim every script already implements it.

## Consequences

CI can distinguish a failed policy from a broken input or execution. Each additional guardrail must preserve these meanings and test its own boundary cases.