# ADR-001: Guardrail Input and Exit-Code Contract

## 1. The Problem
- Invalid JSON ko policy pass samajhne ka risk hai.
- Unlimited input CI ko slow ya unstable kar sakta hai.

## 2. My Decision & Why
- Maine strict JSON validation + clear exit codes चुने; loose parsing reject ki.
- Isse bad input aur real policy failure alag rehte hain.

## 3. How It Works in Code
- `platform-guardrail/main.go`: 1 MiB limit, required fields, unknown fields reject.
- Exit code: pass=0, policy fail=1, input/runtime error=2.
- `platform-guardrail/main_test.go`: malformed aur oversized input tests.

## 4. Interview Cross-Question Shield
- Input format badle to schema aur tests saath update karunga.
- Runtime issue ko policy violation se alag report karunga.
