# Enterprise Platform Mesh — Proof of Work

## Project overview

Enterprise Platform Mesh is an independent platform-engineering repository containing Go and Python guardrails, infrastructure-as-code, Kubernetes configuration, security checks, observability policies, a backup-report verifier, an eBPF traffic-control program, and a FastAPI payment prototype.

The project demonstrates engineering work across platform reliability, infrastructure policy, DevSecOps automation, and low-level networking. It is a portfolio and learning implementation—not a claim of a deployed enterprise platform or production customer service.

## Engineering areas and implementation evidence

### 1. Go platform guardrail

**Code:** `platform-guardrail/`

A Go command-line guardrail reads bounded JSON configuration and evaluates platform settings such as environment, region, replica count, least-privilege and disaster-recovery-related fields.

Evidence includes:
- Go implementation and sample configuration.
- Unit tests in `guardrail_test.go` and `main_test.go`.
- Race-enabled tests, `go vet`, and build steps in the main CI workflow.

### 2. eBPF networking and Go agent

**Code:** `bpf/chaos_tc.c`, `cmd/agent/`, `internal/`

The eBPF TC egress program inspects IPv4/TCP traffic, looks up per-destination-port policies, supports configured packet-drop behaviour, and records per-CPU packet statistics. The Go agent loads and attaches the eBPF object and exposes HTTPS health, admission-validation, and aggregated-statistics endpoints.

Evidence includes:
- eBPF C source and policy/statistics maps.
- Go agent entry point and internal kernel/admission packages.
- Conditional eBPF compilation in the main CI workflow.

The source and conditional compile check do not establish that the program has been attached to a production host or exercised under real network load.

### 3. Infrastructure and deployment guardrails

**Code:** `infra/`, `deploy/`, `platform/`, `security/`

The repository includes Terraform configuration and a Terraform-plan evaluator that checks deletion limits, public exposure, encryption settings, and selected sensitive-port ingress patterns. Kubernetes, Helm, GitOps and security policy configuration are also present.

Evidence includes:
- Terraform modules and environment configuration.
- Python plan-policy evaluator and associated tests.
- Kubernetes/deployment and security policy manifests.
- Terraform formatting/validation and manifest checks in CI.

These files demonstrate infrastructure and policy configuration; they do not prove provisioning in a live AWS, Azure, or GCP account or deployment to a running Kubernetes cluster.

### 4. DevSecOps and supply-chain checks

**Code:** `.github/workflows/`, `security/`, `apps/payment-core/`

Six GitHub Actions workflow definitions cover main verification, Payment Core checks, Zero-Trust policy checks, backup/DR verification, container/GitOps checks, and multi-cloud/observability checks.

The Payment Core workflow defines application tests and security/container verification steps. Other workflows provide focused policy and configuration checks.

A workflow definition is evidence of an automated process being configured, not proof that every workflow has passed. Check the linked Actions run for the exact commit and job results.

### 5. Backup and disaster-recovery report verification

**Code:** `dr-backup/`

The Python verifier validates the structure of a supplied JSON backup report and evaluates readiness signals including report status, non-zero artifact size, backup age against the configured RPO, SHA-256 equality, and whether a restore test is marked as completed.

Evidence includes:
- Report validation and policy evaluation code.
- Unit tests and DR policy/configuration files.
- A dedicated GitHub Actions workflow.

The verifier evaluates supplied evidence. It does not create backups, restore databases, or independently execute a recovery drill.

### 6. SLO and observability guardrails

**Code:** `observability/`

The SLO evaluator validates structured service metrics and reports availability-target breaches, p99 latency threshold breaches, and elevated error-budget burn rates. The repository also contains OpenTelemetry, Prometheus and Grafana configuration.

This demonstrates policy evaluation and observability configuration; it does not establish a live telemetry pipeline or measured service-level performance.

### 7. Payment API prototype

**Code:** `apps/payment-core/`

A separate FastAPI prototype demonstrates API-key authentication, IBAN structure/checksum validation, bounded EUR amounts, EU-region allowlisting, and idempotency-key-based transaction storage using SQLite.

It is an application prototype, not a bank integration, payment rail, settlement service, or regulated financial product.

## Architecture decisions

The repository contains 12 ADR documents:

- ADR-001: guardrail input and exit-code contracts.
- ADR-002: Zero-Trust supply-chain controls.
- ADR-003: disaster-recovery RPO and SLO gates.
- ADR-004: CI artifact and test gates.
- ADR-005: multi-cloud blast radius and drift.
- ADR-008: telemetry and audit traceability.
- ADR-009: secretless authentication and least privilege.
- ADR-016: zero-downtime migrations and backward compatibility.
- ADR-019: least-privilege IAM and RBAC boundaries.
- ADR-020: network segmentation and ingress policy.
- ADR-022: database integrity and idempotent processing.
- ADR-023: API contract versioning and error semantics.

The ADRs record design rationale and boundaries. A documented or proposed decision is not, by itself, proof of an implemented or deployed capability.

## Verification evidence

The main CI workflow completed successfully for main-branch commit `93b22b8b5264074bb5728c61c91d29e89d019c7d` on 26 December 2026:

[GitHub Actions — CI run #51902837980](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/51902837980)

The main workflow covers Go guardrail tests (including race testing), vet/build, Terraform checks, conditional eBPF compilation, and Kubernetes manifest checks.

This is historical verification for the exact commit above. It does not certify later commits or the latest status of every manually triggered workflow. Inspect GitHub Actions for current results.

## Known boundaries

- No production deployment, customer traffic, uptime, or performance benchmark is claimed.
- eBPF source and a conditional compile check do not prove production kernel attachment or live packet handling.
- Terraform and Kubernetes files do not prove that cloud resources or clusters have been provisioned.
- The DR verifier checks a supplied report; it does not perform a restore.
- Observability configuration does not prove that live metrics are being collected.
- The Payment Core is a local prototype and is not connected to a bank or payment network.
- Workflow files describe configured automation; only the individual run results establish whether a particular run passed.

## Suggested technical walkthrough

1. Explain the Go guardrail's input validation and pass/policy-failure/runtime-error exit contract.
2. Walk through the eBPF policy map, TC egress logic, and Go agent lifecycle.
3. Show how Terraform plan checks limit destructive changes and risky exposure.
4. Trace the repository's CI workflows and distinguish automated checks from manual workflows.
5. Explain the backup-report verifier's RPO, checksum, and restore-tested checks.
6. Walk through the SLO evaluator and its alert conditions.
7. Use the ADRs to explain trade-offs, then state the implementation and deployment boundaries honestly.

The strongest evidence is the source code, tests, workflow results, and clearly stated limitations—not repository size or claims of production readiness.
