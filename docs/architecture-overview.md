# Enterprise Platform Mesh — Architecture Overview

This document describes the implementation currently present in this repository. It distinguishes source code and configuration from services that would require a live cloud account, Kubernetes cluster, identity provider or telemetry backend.

## 1. System at a glance

Enterprise Platform Mesh is a collection of platform-engineering components and verification examples. Its main design concern is to make operational constraints explicit and testable: validate inputs, evaluate policy, return a clear result, and keep the relevant evidence in version control and CI.

The repository is **not one deployed platform service**. The Go and Python guardrails, Terraform definitions, Kubernetes manifests, observability configuration and Payment Core example are separate components. The repository does not currently show a single runtime orchestrator wiring every component together.

## 2. Component architecture

| Component | Implementation | Input and behaviour | Current boundary |
|---|---|---|---|
| Platform configuration guardrail | \`platform-guardrail/main.go\` (Go) | Reads a bounded JSON configuration file, rejects unknown/missing fields, validates environment, region, replicas, least privilege and production DR flag | Standalone Go command; reads \`config.json\` by default |
| Rollout guardrail | \`platform/rollout_guardrail.py\` | Reads JSON from stdin; validates rollout fields, replica count, namespace and canary percentage | Standalone Python policy check |
| Infrastructure plan guardrail | \`infra/plan_guardrail.py\` | Reads a Terraform-plan-shaped JSON payload from stdin; checks deletion threshold, public access, encryption and selected exposed ports | Evaluates the supplied payload; does not itself run Terraform |
| Security policy gate | \`security/policy-gate.py\` | Reads a JSON evidence payload; checks OIDC, least privilege, Semgrep/Trivy counts, image digest and Cosign verification flag | Evaluates supplied evidence; does not independently authenticate an identity or verify a registry image |
| Backup / DR verifier | \`dr-backup/dr_verifier.py\` | Reads a backup report; checks status, age against RPO, size, SHA-256 equality and restore-test flag | Validates report data; does not create backups or execute a restore |
| SLO guardrail | \`observability/slo_guardrail.py\` | Reads service SLO values; checks availability, p99 latency and error-budget burn rate | Evaluates supplied measurements; does not collect live telemetry |
| Payment Core | \`apps/payment-core/main.py\` (FastAPI) | API-key protected payment prototype with IBAN checksum validation, amount bounds and SQLite idempotency | Separate application example; not a production payment processor |
| Platform delivery configuration | \`platform/\`, \`deploy/\` | Backstage catalog metadata, Helm chart, GitOps application/promotion YAML and Kubernetes guardrail manifest | Configuration and manifests; cluster deployment is external |
| Telemetry configuration | \`observability/\` | OpenTelemetry Collector, Prometheus rules and Grafana provisioning | Configuration only; live telemetry depends on external runtime services |

## 3. Architecture view

The diagram shows repository components and the intended engineering review path. Arrows indicate a conceptual review/verification sequence, not a claim that all components call one another at runtime.

\`\`\`mermaid
flowchart TB
    DEV["Developer change"] --> GIT["Git repository"]
    GIT --> CI["GitHub Actions"]

    CI --> GO["Go platform config guardrail"]
    CI --> PY["Python policy checks"]
    CI --> TF["Terraform validation"]
    CI --> APP["Payment Core tests and image build"]

    PY --> ROLL["Rollout guardrail"]
    PY --> SEC["Security policy gate"]
    PY --> INFRA["Terraform plan guardrail"]
    PY --> DR["Backup / DR report verifier"]
    PY --> SLO["SLO guardrail"]

    GO --> RESULT["Exit status and check output"]
    ROLL --> RESULT
    SEC --> RESULT
    INFRA --> RESULT
    DR --> RESULT
    SLO --> RESULT
    TF --> RESULT
    APP --> RESULT

    RESULT --> REVIEW["Review CI logs, tests and policy evidence"]

    PLATFORM["Helm, GitOps and Kubernetes YAML"] -. "deployment configuration" .-> CLUSTER["External Kubernetes cluster"]
    OTEL["OpenTelemetry / Prometheus / Grafana config"] -. "requires runtime services" .-> TELEMETRY["External telemetry backend"]
    TF --> CLOUD["External cloud account (when provisioned)"]
\`\`\`

## 4. Trust boundaries and data flow

### 4.1 Repository and CI boundary

- Source and configuration are versioned in Git.
- GitHub Actions checks are defined under \`.github/workflows/\`.
- The main verification workflow runs on pushes and pull requests targeting \`main\`.
- The auxiliary Zero-Trust, Backup/DR, Container/GitOps and Multi-Cloud/Observability workflows are manually dispatched in their current configuration.
- The Payment Core workflow has its own application-path triggers.

A successful workflow run is evidence only for the steps that actually ran. Conditional or skipped steps must not be interpreted as completed checks.

### 4.2 Policy input boundary

The standalone Python policy tools consume JSON from standard input. They validate the payload shape before evaluating rules. Their exit contracts are:

| Exit code | Meaning |
|---:|---|
| \`0\` | Supplied input passed the policy check |
| \`1\` | Input was valid, but one or more policy rules were violated |
| \`2\` | Input or runtime validation failed |

The Go platform guardrail follows the same broad result convention. It reads its configuration from a file and enforces a 1 MiB input limit.

These tools evaluate the evidence supplied to them. They do not automatically discover cloud state, query a cluster, fetch a backup or collect SLO measurements.

### 4.3 Application boundary

Payment Core is a separate FastAPI example. It requires \`PAYMENT_API_KEY\` at startup, validates IBAN structure and Mod-97 checksum, restricts the amount to a configured EUR range, and stores idempotency/transaction data in SQLite. Its application and tests are under \`apps/payment-core/\`.

This example is for demonstrating application and pipeline controls. It does not implement bank connectivity, settlement, regulated payment processing or production-grade financial operations.

### 4.4 Infrastructure and cluster boundary

Terraform configuration is stored under \`infra/\` and \`deploy/terraform/\`. Kubernetes, Helm and GitOps configuration is stored under \`deploy/\` and \`platform/\`. These files describe intended resources and deployment configuration; applying them requires separately configured credentials, providers, cluster services and operational approval.

## 5. Infrastructure, platform and delivery configuration

### Terraform

- \`infra/environments/\` contains development, staging and production environment configuration.
- \`infra/modules/baseline/\` and \`infra/modules/multi-cloud-k8s/\` contain reusable Terraform module definitions.
- \`infra/eu-multi-region/\` contains additional regional infrastructure configuration.
- \`infra/plan_guardrail.py\` evaluates a supplied plan representation against selected safety rules.

The presence of Terraform files does not prove that any environment has been provisioned.

### Kubernetes, Helm and GitOps

- \`deploy/k8s-guardrail.yaml\` contains Kubernetes resources for the guardrail/webhook configuration.
- \`platform/charts/platform-gateway/\` contains a Helm chart.
- \`platform/gitops/\` contains application and environment-promotion configuration.
- \`platform/catalog-info.yaml\` and component catalog files provide platform catalog metadata.

The manifest references external runtime dependencies, including cert-manager and a container image. Those dependencies must exist and be configured in a target cluster before the manifest can operate.

## 6. Observability and recovery configuration

### Observability

The \`observability/\` directory contains:
- OpenTelemetry Collector configuration.
- Prometheus scrape, alert and recording-rule configuration.
- Grafana datasource, dashboard and alert provisioning.
- A Python SLO guardrail for supplied availability, p99 latency and error-budget values.

No live service-level measurements are implied by the configuration or policy code alone.

### Backup and disaster recovery

The \`dr-backup/\` directory contains report-verification code, policy/configuration files and tests. The verifier checks a supplied report's backup status, age, RPO threshold, size, checksum and restore-test indicator. It does not create a backup or run a recovery drill itself.

## 7. Verification workflow map

The repository currently defines six GitHub Actions workflows.

| Workflow file | Trigger | What it checks |
|---|---|---|
| \`.github/workflows/verify.yml\` | Push / pull request to \`main\` | Go module tests, vet and build; Terraform formatting/init/validation; conditional eBPF compilation; Kubernetes manifest presence |
| \`.github/workflows/payment-core-devsecops.yml\` | Payment Core paths and workflow changes | pytest, Bandit, pip-audit, Docker build and container health smoke check |
| \`.github/workflows/ci-zero-trust-gate.yml\` | Manual dispatch | Python syntax, Terraform/Helm checks when applicable, Semgrep and Trivy |
| \`.github/workflows/backup-dr-verification.yml\` | Manual dispatch | Platform Python syntax and backup/DR repository-layout readiness |
| \`.github/workflows/container-signing-gitops.yml\` | Manual dispatch | Helm and Docker tooling checks, Cosign CLI availability |
| \`.github/workflows/multi-cloud-observability-sync.yml\` | Manual dispatch | Platform Python syntax and Terraform validation when applicable |

Important interpretation:
- The manual Backup/DR workflow is a readiness/layout check, not a restore drill.
- The Container/GitOps workflow installs and checks tooling; it does not sign and publish an image or deploy a cluster.
- The Multi-Cloud/Observability workflow does not synchronize live cloud accounts or telemetry backends.
- The Zero-Trust workflow runs real static/security scans and can fail when findings are present.
- The main workflow's Kubernetes check verifies manifest presence; it is not a schema validation or cluster integration test.

Always use the individual Actions run and job logs to determine which steps passed, failed or were skipped for a particular commit.

## 8. Repository map

\`\`\`text
enterprise-platform-mesh/
├── .github/workflows/       # Six CI and verification workflow definitions
├── apps/payment-core/      # FastAPI application prototype and tests
├── assets/                 # Repository assets and walkthrough media
├── bpf/                    # eBPF / Traffic Control source
├── cmd/agent/              # Agent command area
├── deploy/                 # Kubernetes manifest, scripts and Terraform
├── docs/                   # Architecture, runbooks and ADRs
├── dr-backup/              # Backup and DR report verifier/tests
├── infra/                  # Terraform environments, modules and plan policy
├── internal/               # Internal implementation packages
├── observability/          # OTel, Prometheus, Grafana and SLO guardrail
├── platform/               # Catalog, Helm, GitOps and rollout guardrail
├── platform-guardrail/     # Go configuration guardrail and tests
├── security/               # Security policy gate and Kubernetes policies
└── tools/                  # Engineering utilities
\`\`\`

## 9. Current scope and explicit non-goals

The repository currently demonstrates:
- Standalone Go and Python guardrail implementations with tests.
- Terraform configuration and a Terraform-plan policy evaluator.
- Kubernetes, Helm and GitOps configuration.
- Security policy evaluation and configured CI security scans.
- A FastAPI payment application prototype and its DevSecOps workflow.
- Observability configuration, SLO evaluation logic and DR report verification.

The repository does **not** by itself demonstrate:
- A production deployment across AWS, Azure or Google Cloud.
- A running multi-cluster Kubernetes platform or active GitOps reconciliation.
- Live OIDC/IAM integration or enforced cluster-wide admission policy.
- A completed backup restore drill or measured production RPO.
- Live production telemetry or achieved SLOs.
- A production payment service or regulatory certification.
- Image signing and publication performed by the manual Container/GitOps readiness workflow.

These boundaries are deliberate documentation safeguards: implementation, configuration, CI evidence and live operations are different kinds of proof.

## 10. Useful source entry points

- [Go platform guardrail](../platform-guardrail/main.go)
- [Rollout guardrail](../platform/rollout_guardrail.py)
- [Terraform plan guardrail](../infra/plan_guardrail.py)
- [Security policy gate](../security/policy-gate.py)
- [Backup / DR verifier](../dr-backup/dr_verifier.py)
- [SLO guardrail](../observability/slo_guardrail.py)
- [Payment Core application](../apps/payment-core/main.py)
- [Main CI workflow](../.github/workflows/verify.yml)
- [Architecture decisions](./)

---

*This overview is maintained against the source and workflow definitions in the repository. When implementation changes, update the relevant component description and its verification boundary alongside the code.*
