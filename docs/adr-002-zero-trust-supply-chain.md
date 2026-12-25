# ADR-002: Zero-Trust Supply-Chain Checks

## 1. The Problem
- Vulnerable dependency ya unverified image delivery tak pahunch sakti hai.
- Mutable tags aur static credentials trust kam karte hain.

## 2. My Decision & Why
- Maine OIDC readiness, least privilege, Semgrep, Trivy aur Cosign checks चुने.
- Sirf tag-based image ko reject kiya; immutable digest verify hota hai.

## 3. How It Works in Code
- `security/policy-gate.py`: policy payload aur image digest validate karta hai.
- `security/`: policy aur attestation config rakhta hai.
- `.github/workflows/ci-zero-trust-gate.yml`: manual security/config checks chalata hai.

## 4. Interview Cross-Question Shield
- Cloud OIDC trust aur registry signing provider par configure karne honge.
- Passing policy input live cloud authentication ka proof nahi hai.
