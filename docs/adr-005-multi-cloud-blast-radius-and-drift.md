# ADR-005: Infrastructure Plan Blast-Radius Guardrails

## 1. The Problem
- Ek Terraform apply bahut resources delete kar sakta hai.
- Public access ya disabled encryption sensitive systems expose kar sakte hain.

## 2. My Decision & Why
- Maine apply se pehle plan JSON evaluate karna चुना; blind apply reject kiya.
- Delete ceiling, public exposure aur encryption rules explicit rakhe.

## 3. How It Works in Code
- `infra/plan_guardrail.py`: max deletes, public access, encryption aur risky ports check.
- `infra/test_plan_guardrail.py`: safe, violating aur malformed plans test karta hai.
- Terraform config `infra/` aur `deploy/terraform/` mein hai; evaluator apply nahi karta.

## 4. Interview Cross-Question Shield
- Unknown plan fields detect na hon to policy schema expand karunga.
- Apply se pehle plan review zaroori hai; live drift auto-fix claim nahi karta.
