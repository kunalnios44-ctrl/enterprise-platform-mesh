<p align="center">
  <img src="./assets/enterprise-platform-mesh-banner.svg" width="100%" alt="Enterprise Platform Mesh — infrastructure and platform engineering" />
</p>

<h1 align="center">Enterprise Platform Mesh</h1>

<p align="center">
  <strong>Platform Engineering · Cloud Infrastructure · DevSecOps · Reliability Engineering</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/enterprise-platform-mesh/verify.yml?branch=main&label=Main%20CI&logo=githubactions&logoColor=white" alt="Main CI status" /></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main"><img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/enterprise-platform-mesh?label=Last%20commit" alt="Last commit" /></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh"><img src="https://img.shields.io/github/repo-size/kunalnios44-ctrl/enterprise-platform-mesh?label=Repository%20size" alt="Repository size" /></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-see%20repository-lightgrey" alt="License information" /></a>
</p>

<p align="center">
  <a href="#project-overview">Overview</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#engineering-domains">Engineering domains</a> ·
  <a href="#verification-and-ci">Verification</a> ·
  <a href="#repository-map">Repository map</a> ·
  <a href="#engineering-decisions">ADRs</a>
</p>

---

## Project overview

**Enterprise Platform Mesh** is a hands-on platform-engineering repository. It brings together small, inspectable implementations for platform guardrails, infrastructure policy checks, Kubernetes delivery configuration, application security, observability and disaster-recovery readiness.

The project is organized around a practical engineering question:

> How can a platform make unsafe changes easier to detect, operational behaviour easier to inspect, and delivery decisions easier to verify?

Rather than presenting a single deployable product, the repository groups related engineering components, tests, configuration and CI workflows into one portfolio project. Each domain can be reviewed directly from its source.

### At a glance

| Area | What is in the repository |
|---|---|
| Platform engineering | Go guardrail component, platform catalog metadata, Helm chart and rollout policies |
| Infrastructure | Terraform environments and reusable modules, plus a plan-policy checker |
| Security | JSON policy gate, Kubernetes security policies, OIDC/RBAC guardrail configuration |
| Workload example | FastAPI Payment Core with API-key authentication, IBAN validation and idempotency |
| Reliability | SLO policy checker, backup/DR report verifier and related tests |
| Observability | OpenTelemetry Collector, Prometheus rules and Grafana provisioning |
| Delivery | GitHub Actions workflows for repository and workload verification |

## Architecture

The repository separates concerns into five cooperating engineering areas.

| Layer | Responsibility | Main locations |
|---|---|---|
| Source and delivery | Validate changes and run repository/workload checks | \`.github/workflows/\` |
| Policy and platform controls | Evaluate policy inputs, rollout constraints and access guardrails | \`platform/\`, \`platform-guardrail/\`, \`security/\` |
| Infrastructure and workloads | Keep infrastructure definitions and workload configuration reviewable | \`infra/\`, \`deploy/\`, \`apps/\` |
| Telemetry and reliability | Define metrics, alerts, SLO checks and recovery-report validation | \`observability/\`, \`dr-backup/\` |
| Engineering knowledge | Record architecture decisions, operational guidance and repository conventions | \`docs/\` |

### Change-to-operations flow

\`\`\`mermaid
flowchart TD
    A[Code or configuration change] --> B[GitHub Actions]
    B --> C[Build, test and static checks]
    C --> D[Policy and security evaluation]
    D --> E[Infrastructure and workload configuration]
    E --> F[Telemetry and SLO evaluation]
    F --> G[Backup and recovery readiness review]
    G --> H[Review logs, evidence and engineering decisions]
\`\`\`

This is the repository's engineering model. It does not imply that cloud infrastructure is currently provisioned or that a production cluster is running.

## Engineering domains

### 1. Platform engineering and guardrails

- Go-based component in \`platform-guardrail/\`.
- Platform catalog metadata and a platform-gateway Helm chart under \`platform/\`.
- GitOps application and environment-promotion configuration.
- A rollout guardrail script and its test module.

The focus is on making platform constraints explicit and keeping policy logic reviewable.

### 2. Infrastructure as Code

- Terraform environments for development, staging and production.
- Reusable baseline and multi-cloud Kubernetes modules.
- An infrastructure-plan policy checker in \`infra/plan_guardrail.py\`.
- Tests covering safe plans and policy violations.

The Terraform files describe infrastructure configuration. They are not evidence that the resources have been deployed to live cloud accounts.

### 3. Security and Zero Trust

- JSON policy evaluation in \`security/policy-gate.py\`.
- Kubernetes runtime and Kyverno policy configuration.
- OIDC/RBAC guardrail configuration.
- Supply-chain attestation policy material.
- Semgrep and Trivy steps in the manually triggered Zero-Trust workflow.

The policy checker evaluates supplied evidence and configuration. A policy file or CI step alone does not establish that a live identity provider, cluster admission controller or image-signing service is enforcing the policy.

### 4. Payment Core application example

The FastAPI application under \`apps/payment-core/\` is a security-focused engineering prototype. Its implementation includes:

- Required API-key authentication.
- IBAN structure and ISO-13616 Mod-97 checksum validation.
- EU-region allowlist enforcement.
- Bounded EUR payment amounts.
- Idempotency-key handling backed by SQLite.
- A health endpoint and an automated test module.

The dedicated Payment Core workflow is configured to run pytest, Bandit, pip-audit, a Docker build and a container health smoke check when its configured application paths change.

**Scope:** this is a demonstration workload, not a production payment processor or regulated financial service.

### 5. Observability and reliability

- OpenTelemetry Collector configuration.
- Prometheus scrape, alert and recording-rule configuration.
- Grafana datasource, dashboard and alert provisioning.
- SLO evaluation for availability, p99 latency and error-budget burn rate.
- Backup/DR report validation for age, RPO, checksum and restore-test evidence.

These are configuration and policy components in the repository. They do not represent live telemetry, a completed restore drill or measured production SLOs.

## Docker and Kubernetes

The project includes a short visual walkthrough:

**[Watch the Docker vs Kubernetes walkthrough (MP4)](./assets/VID_20261206_131259.mp4)**

| Docker | Kubernetes |
|---|---|
| Builds and runs containers | Orchestrates workloads across a cluster |
| Defines images, containers, networks and volumes | Defines Pods, Deployments, Services and desired state |
| Focuses on packaging and container execution | Focuses on scheduling, service discovery and workload management |

Docker and Kubernetes solve related but different problems. Kubernetes can use container runtimes other than Docker.

## Verification and CI

The repository contains six workflow definitions. They have different trigger scopes; they are not all intended to run on every commit.

| Workflow | Trigger model | Verification scope |
|---|---|---|
| [Main CI](.github/workflows/verify.yml) | Push and pull request to \`main\` | Conditional Go, Terraform and eBPF checks; Kubernetes manifest presence check |
| [Payment Core DevSecOps](.github/workflows/payment-core-devsecops.yml) | Payment Core paths and workflow changes | pytest, Bandit, pip-audit, Docker build and container health smoke check |
| [Zero-Trust Gate](.github/workflows/ci-zero-trust-gate.yml) | Manual dispatch | Python syntax, Terraform/Helm checks when applicable, Semgrep and Trivy |
| [Backup & DR Readiness](.github/workflows/backup-dr-verification.yml) | Manual dispatch | Platform Python syntax and repository layout readiness |
| [Container & GitOps Readiness](.github/workflows/container-signing-gitops.yml) | Manual dispatch | Helm and Docker tooling checks, Cosign CLI availability |
| [Multi-Cloud & Observability Readiness](.github/workflows/multi-cloud-observability-sync.yml) | Manual dispatch | Platform Python syntax and Terraform validation when applicable |

### Reading CI results correctly

- A green run means the steps actually executed in that run completed successfully; conditional steps may be skipped when their target files are absent.
- The Main CI workflow's Kubernetes step currently checks for a manifest's presence; it is not a Kubernetes schema or cluster validation.
- The auxiliary Backup/DR and Container/GitOps workflows are readiness checks. They do not execute a full restore drill, deploy a cluster or sign and publish an image.
- The Zero-Trust workflow is intentionally strict: Semgrep or Trivy findings can fail the run. A failed security gate should be investigated, not described as a pass.

**Latest workflow evidence checked on 12 December 2026:** the latest Main CI run for commit `7deef3f` completed successfully. Its build job completed the Go setup, eBPF check, Go test/vet/build, Terraform checks and Kubernetes manifest-presence check. This confirms the configured Main CI steps passed for that run; it does not prove a live cluster deployment.

The Payment Core DevSecOps run for the same commit failed during the automated pytest step. Bandit, pip-audit, Docker build and container smoke-check steps were skipped because the test step failed. Treat this as an outstanding test failure, not a successful security or runtime verification.

The separately dispatched Zero-Trust run for commit `d411fb6` also failed at Semgrep with 17 blocking findings. These workflow results are independent and must not be conflated.

- [Latest Main CI — success, commit `7deef3f`](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/48950632280)
- [Payment Core DevSecOps — pytest failure, commit `7deef3f`](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/48950632251)
- [Zero-Trust Gate — Semgrep findings](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/48948576321)
- [All workflow runs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions)

## Technology stack

<p align="center">
  <img src="https://skillicons.dev/icons?i=go,python,c,linux,docker,kubernetes,terraform,aws,azure,githubactions,prometheus,grafana" alt="Go, Python, C, Linux, Docker, Kubernetes, Terraform, AWS, Azure, GitHub Actions, Prometheus and Grafana" />
</p>

| Technology | Use in this repository |
|---|---|
| Go | Platform guardrail component |
| Python | Policy evaluators, FastAPI workload and test modules |
| C / eBPF | Linux Traffic Control source area |
| Terraform / HCL | Environment and infrastructure module definitions |
| Docker | Workload container packaging and smoke-check configuration |
| Kubernetes / Helm | Platform and workload configuration |
| GitHub Actions | Automated and manually dispatched verification workflows |
| OpenTelemetry / Prometheus / Grafana | Telemetry and monitoring configuration |

## Repository map

\`\`\`text
enterprise-platform-mesh/
├── .github/workflows/       # Six CI and verification workflow definitions
├── apps/payment-core/      # FastAPI payment prototype and tests
├── assets/                 # Repository banner and walkthrough media
├── bpf/                    # eBPF / Traffic Control source
├── cmd/agent/              # Platform agent command area
├── deploy/                 # Kubernetes guardrail and helper scripts
├── docs/                   # Architecture, runbooks and decision records
├── dr-backup/              # Backup and DR verification code/tests
├── infra/                  # Terraform environments, modules and policy checks
├── internal/               # Internal implementation packages
├── observability/          # OTel, Prometheus, Grafana and SLO guardrails
├── platform/               # Catalog, Helm chart, GitOps and rollout policy
├── platform-guardrail/     # Go guardrail component and tests
├── security/               # Security policy configuration and tests
└── tools/                  # Engineering utilities
\`\`\`

## Engineering decisions

The repository has **19 numbered ADR documents** (\`docs/adr-001\` through \`docs/adr-019\`) and an additional architecture decision record under \`docs/adr/\`.

The decisions cover guardrail exit contracts, Zero Trust, disaster recovery and SLO gates, CI evidence, multi-cloud blast radius, deterministic execution, release promotion, telemetry, least privilege, immutable artifacts, canary safety, capacity controls, dependency hygiene, incident response, configuration drift, migrations, environment isolation and IAM/RBAC boundaries.

- [Browse all decision records](./docs/)
- [Architecture overview](./docs/architecture-overview.md)
- [Architecture detail](./docs/architecture.md)
- [Guardrail operations runbook](./docs/runbook-guardrail-operations.md)
- [Repository structure and hygiene](./docs/repository-structure-and-hygiene.md)

## Engineering approach

**Design → Implement → Test → Verify → Observe → Review**

The repository is intended to be evaluated through its actual implementation: source files, policy logic, tests, infrastructure definitions, workflow YAML, run logs and architecture decisions.

Useful starting points:

1. Read the [architecture overview](./docs/architecture-overview.md).
2. Inspect the [platform guardrail](./platform-guardrail/).
3. Review the [security policy gate](./security/policy-gate.py).
4. Explore the [infrastructure plan guardrail](./infra/plan_guardrail.py).
5. Review the [observability SLO guardrail](./observability/slo_guardrail.py).
6. Inspect the [Payment Core prototype](./apps/payment-core/).

## Project status and boundaries

This is an actively developed engineering portfolio project. Its repository contents demonstrate implementation work and configured verification paths; they do not, by themselves, prove production deployment, regulatory compliance, live multi-cloud operation, production-scale resilience or a completed disaster-recovery exercise.

Workflow status is time-specific. Use the linked GitHub Actions run and its logs as the source of truth for what passed, failed or was skipped.

---

<p align="center">
  <strong>Built as an inspectable platform-engineering portfolio.</strong><br />
  <a href="https://github.com/kunalnios44-ctrl">GitHub · kunalnios44-ctrl</a>
</p>
