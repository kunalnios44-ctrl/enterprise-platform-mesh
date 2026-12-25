# ADR-008: Guardrail Output and Operational Traceability

## 1. The Problem
- Vague failure message se engineer root cause nahi samajh pata.
- Decision history na ho to policy change review mushkil hota hai.

## 2. My Decision & Why
- Maine named outcomes, stderr diagnostics aur version-controlled notes चुने.
- Local output ko centralized immutable audit log nahi maanta.

## 3. How It Works in Code
- `platform-guardrail/main.go`: reason ke saath error aur distinct exit codes.
- `security/`, `infra/`, `dr-backup/`, `observability/`: named evaluator outcomes.
- `docs/runbook-guardrail-operations.md`: operational guidance.

## 4. Interview Cross-Question Shield
- Failure trace karne ke liye exact commit aur Actions run correlate karunga.
- Central audit logging chahiye to dedicated log backend add karna hoga.
