# ADR-004: CI Verification Gates

## 1. The Problem
- Broken guardrail code late stage tak pahunch sakta hai.
- Live-service dependent tests repeatable CI ko slow karte hain.

## 2. My Decision & Why
- Maine deterministic tests, static checks aur config validation चुने.
- Manual workflow definition ko successful deployment ka proof nahi maanta.

## 3. How It Works in Code
- `.github/workflows/verify.yml`: main Go, Terraform aur repository checks.
- `platform-guardrail/`, `security/`, `infra/`, `dr-backup/`: checks aur tests.
- Har workflow ka actual Actions result separately inspect karta hoon.

## 4. Interview Cross-Question Shield
- Extra gates CI time badhate hain; high-value checks ko priority dunga.
- Ek workflow green hone se manually triggered doosra workflow green prove nahi hota.
