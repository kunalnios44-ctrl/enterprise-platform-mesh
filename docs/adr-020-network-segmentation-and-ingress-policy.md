# ADR-020: Network Segmentation and Explicit Ingress

## 1. The Problem
- Broad CIDR rules admin aur database ports expose kar sakte hain.
- Identity check alone workload-to-workload traffic restrict nahi karta.

## 2. My Decision & Why
- Maine Terraform plan mein broad CIDR + sensitive ports reject karna चुना.
- Default-deny NetworkPolicy ko dependency inventory ke bina claim nahi kiya.

## 3. How It Works in Code
- `infra/plan_guardrail.py`: 0.0.0.0/0 on ports 22, 3389, 5432, 3306 flag.
- `infra/test_plan_guardrail.py`: network rule evaluator tests.
- `deploy/k8s-guardrail.yaml`: cluster ingress requirements review point.

## 4. Interview Cross-Question Shield
- Restrictive rules se valid traffic block ho sakta hai; dependency inventory verify karunga.
- Plan check live cloud ya Kubernetes segmentation enforce hone ka proof nahi hai.
