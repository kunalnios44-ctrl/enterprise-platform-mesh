# ADR-001: Guardrail Input and Exit-Code Contract

- **Status:** Accepted
- **Scope:** JSON-driven command-line guardrails.

## Problem
- CI must distinguish a policy failure from invalid input.
- Unbounded or loosely parsed input makes checks unpredictable.

## Decision
Use exit codes `0` for pass, `1` for policy violation, and `2` for invalid input or evaluation failure. JSON input is limited to 1 MiB and validated strictly.

## Implementation
- `platform-guardrail/main.go` enforces the size limit, required fields, unknown-field rejection, and exit codes.
- `dr-backup/dr_verifier.py` applies bounded JSON parsing and the same outcome contract.
- `platform-guardrail/main_test.go` covers malformed, missing, null, trailing, and oversized input.

## Trade-off & Failure Shield
- Strict schemas reject unexpected fields; schema changes require coordinated updates.
- Separate exit codes keep malformed data from being mistaken for a policy decision.
