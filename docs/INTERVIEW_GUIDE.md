# Enterprise Platform Mesh — Interview Guide

## 1. 60-Second Platform Pitch

- **Opening:** Enterprise Platform Mesh is a platform-engineering project built around infrastructure validation, security guardrails, deployment safety, and operational resilience.
- **Go Platform Guardrail:** `platform-guardrail/` validates bounded JSON configuration, rejects unknown or missing fields, and checks environment, region, replicas, least privilege, and production DR requirements.
- **Python Policy Gates:** Security, DR, SLO, rollout, and Terraform evaluators check structured inputs and return clear pass, violation, or runtime-error results.
- **Terraform Safety:** `infra/plan_guardrail.py` checks deletion limits, public exposure, encryption, and sensitive-port access before infrastructure changes are approved.
- **Kubernetes & Helm:** `deploy/` and `platform/` contain deployment manifests, Helm configuration, RBAC templates, TLS certificates, and admission webhook configuration.
- **Go + eBPF Agent:** `cmd/agent/` loads and attaches the eBPF program. `bpf/chaos_tc.c` applies configurable TCP egress packet-drop policies and maintains per-CPU traffic statistics.
- **CI/CD:** GitHub Actions runs Go tests, vet, builds, Terraform validation, conditional eBPF compilation, and Kubernetes manifest checks. Separate manually triggered workflows provide security and additional readiness checks.

**Architecture boundary:** CI validates repository code and configuration. Actual cloud provisioning, cluster rollout, live telemetry, and external identity integration require separate environment configuration and execution.

**Screen-share order:** `README.md` → `platform-guardrail/` → `security/` and `infra/` → `deploy/` and `platform/` → `cmd/agent/` and `bpf/` → `.github/workflows/` → `docs/adr-*.md`.

## 2. Top 5 CTO Rapid-Fire Q&A

**Q1. How does the Go platform guardrail validate infrastructure configs?**

It reads a bounded JSON file, validates required fields, and rejects unknown or malformed input. It then checks environment-specific rules and returns separate exit codes for success, policy violations, and runtime errors.

**Q2. What do the eBPF program and Go agent do?**

The eBPF program attaches to TC egress and applies configurable TCP packet-drop policies using kernel maps. The Go agent loads the program, manages attachment, exposes HTTPS health, validation, and statistics endpoints, and handles graceful shutdown.

**Q3. How do you prevent risky Terraform changes or bad deployments?**

The Terraform policy evaluator checks deletion limits, public exposure, encryption, and sensitive ports. Deployment guardrails and CI checks provide additional validation before changes proceed.

**Q4. How are Kubernetes workloads hardened?**

The manifests define scoped service accounts, RBAC, TLS-backed admission validation, resource limits, read-only root filesystems, and restricted Linux capabilities for the agent. The admission webhook uses a fail-closed policy for applicable pod requests.

**Q5. What is the boundary between checked-in policies/manifests and live cloud rollout?**

The repository contains executable policy evaluators, infrastructure definitions, and deployment configuration. Applying Terraform, deploying Helm releases, establishing cloud identity, and connecting live telemetry require external environment integration.

## 3. Core ADR Quick Reference — 12 Decisions

| ADR | One-line architectural decision |
|---|---|
| ADR-001 | Strict bounded JSON input and distinct exit codes. |
| ADR-002 | Zero-trust supply-chain and image verification policies. |
| ADR-003 | Backup RPO, checksum, restore-readiness, and SLO checks. |
| ADR-004 | Automated CI verification before accepting changes. |
| ADR-005 | Terraform deletion limits and infrastructure blast-radius checks. |
| ADR-008 | Clear guardrail output and version-controlled operational decisions. |
| ADR-009 | Federated identity and fail-closed credential handling. |
| ADR-016 | Backward-compatible schemas and explicit contract validation. |
| ADR-019 | Least-privilege IAM and Kubernetes RBAC. |
| ADR-020 | Sensitive ingress checks and proposed network segmentation. |
| ADR-022 | Durable idempotency keys and safe retry handling. |
| ADR-023 | Versioned API routes and predictable HTTP errors. |

*ADR status matters: ADR-020, ADR-022, and ADR-023 are marked Proposed in their current documents.*

---

**Final interview reminder:** Explain the problem, the design decision, the implementation file, and how you verified it. Never confuse a checked-in configuration with a live production deployment.
