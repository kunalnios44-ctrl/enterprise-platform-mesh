# Enterprise Platform Mesh

**Platform engineering · Cloud infrastructure · DevSecOps · Reliability**

[![Main CI](https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/enterprise-platform-mesh/verify.yml?branch=main&label=main%20CI)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml)
[![Last commit](https://img.shields.io/github/last-commit/kunalnios44-ctrl/enterprise-platform-mesh)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main)
[![Repository size](https://img.shields.io/github/repo-size/kunalnios44-ctrl/enterprise-platform-mesh)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh)

Enterprise Platform Mesh is an engineering portfolio repository containing independent platform guardrails, infrastructure checks, security policy examples, delivery configuration, observability rules and a small FastAPI application. The components are kept inspectable so a reviewer can follow their inputs, validation logic, tests and CI configuration.

This is a collection of working examples and configuration—not a single deployed platform product.

## What is implemented

| Area | Repository implementation |
|---|---|
| Platform guardrails | Go configuration validator and Python rollout policy checker |
| Infrastructure | Terraform configuration and a Terraform-plan JSON policy checker |
| Security | JSON evidence policy gate, Kubernetes/Kyverno policy configuration and security workflow |
| Application | FastAPI Payment Core example with API-key authentication, IBAN checksum validation, amount limits and SQLite-backed idempotency |
| Reliability | SLO policy evaluator and backup/DR report verifier |
| Observability | OpenTelemetry Collector, Prometheus rules and Grafana provisioning |
| Delivery | Helm chart, Kubernetes manifests, GitOps configuration and GitHub Actions workflows |

## Architecture

The repository keeps policy tools separate from the systems they evaluate.

~~~mermaid
flowchart TD
    A[Source and configuration changes] --> B[GitHub Actions]
    B --> C[Build, tests and static checks]
    C --> D[Policy evaluators]
    D --> E[Check results and logs]
    E --> F[Engineering review]

    G[Terraform / Kubernetes / Helm / GitOps configuration] -.-> H[External infrastructure]
    I[OpenTelemetry / Prometheus / Grafana configuration] -.-> J[External telemetry services]
    K[Payment Core example] --> L[Application tests and container checks]
~~~

The diagram describes the repository's review and configuration boundaries. It does not imply that the external infrastructure or telemetry services are provisioned, or that every component is connected at runtime.

### Main components

- **Go platform configuration guardrail** — validates a bounded JSON configuration, including environment, region, replica and selected operational settings.
- **Rollout guardrail** — checks rollout input such as namespace, replicas and canary percentage.
- **Infrastructure plan guardrail** — evaluates a supplied Terraform-plan-shaped JSON document for selected risky changes.
- **Security policy gate** — evaluates supplied evidence for controls such as OIDC, least privilege, scanner findings and image-signature metadata.
- **Backup/DR verifier** — validates a supplied report's status, age, checksum and restore-test field. It does not create backups or run a restore.
- **SLO guardrail** — evaluates supplied availability, latency and error-budget values. It does not collect production telemetry.
- **Payment Core** — a separate FastAPI demonstration workload; it is not a production payment processor.

For implementation details and boundaries, see the [architecture overview](docs/architecture-overview.md).

## CI and verification

Workflow definitions live in [the workflows directory](.github/workflows/). Their configured triggers and checks are:

| Workflow | Trigger | What it checks |
|---|---|---|
| [Main CI](.github/workflows/verify.yml) | Push and pull request to main | Go tests (race), vet and build; Terraform formatting, initialization and validation; conditional eBPF compilation; Kubernetes manifest presence |
| [Payment Core DevSecOps](.github/workflows/payment-core-devsecops.yml) | Payment Core changes and its workflow | pytest, Bandit, pip-audit, Docker image build and container health endpoint |
| [Zero-Trust Gate](.github/workflows/ci-zero-trust-gate.yml) | Manual dispatch | Python syntax, Terraform and Helm checks when applicable, Semgrep and Trivy |
| [Backup / DR Readiness](.github/workflows/backup-dr-verification.yml) | Manual dispatch | Python syntax and directory-layout presence |
| [Container / GitOps Readiness](.github/workflows/container-signing-gitops.yml) | Manual dispatch | Python syntax, Helm lint, Docker Buildx and Cosign CLI availability |
| [Multi-Cloud / Observability Readiness](.github/workflows/multi-cloud-observability-sync.yml) | Manual dispatch | Python syntax, Terraform validation when applicable and directory-layout presence |

### How to interpret these checks

- A workflow badge reflects the latest run for that workflow and branch; inspect the run logs for the exact commit and steps.
- A skipped or conditional step is not a passing test.
- The Main CI Kubernetes step checks that a manifest exists and is non-empty; it does not validate or deploy a live cluster.
- The Backup/DR workflow checks repository layout and Python syntax; it does not perform a backup or restore drill.
- The Container/GitOps workflow checks tooling and configuration; it does not sign an image or deploy an application.
- The security workflow's scanner steps can fail the run. Findings should be reviewed rather than described as a successful security result.

[View all workflow runs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions).

## Technology

- **Go** — platform configuration guardrail.
- **Python** — policy evaluators, automation and FastAPI application.
- **Terraform / HCL** — infrastructure definitions and validation.
- **Docker** — application image build and smoke-check configuration.
- **Kubernetes / Helm / GitOps** — workload and platform delivery configuration.
- **OpenTelemetry / Prometheus / Grafana** — telemetry and monitoring configuration.
- **C / eBPF** — Linux Traffic Control source area, with compilation conditional on source-file presence.

## Repository map

~~~text
enterprise-platform-mesh/
├── .github/workflows/       # CI and manually dispatched verification
├── apps/payment-core/       # FastAPI example and tests
├── assets/                  # Banner and walkthrough media
├── bpf/                     # eBPF / Traffic Control source
├── cmd/agent/               # Agent command area
├── deploy/                  # Kubernetes and Terraform deployment config
├── docs/                    # Architecture, runbooks and decision records
├── dr-backup/               # Backup / DR report verifier
├── infra/                   # Infrastructure policy checks and IaC
├── observability/           # SLO and telemetry configuration
├── platform/                # Rollout policy, catalog and GitOps config
├── platform-guardrail/      # Go guardrail and tests
├── security/                # Security policy gate and tests
└── tools/                   # Engineering utilities
~~~

## Architecture decisions and documentation

The repository includes numbered architecture decision records and supporting engineering documentation.

- [Architecture overview](docs/architecture-overview.md)
- [Architecture detail](docs/architecture.md)
- [Guardrail operations runbook](docs/runbook-guardrail-operations.md)
- [Repository structure and hygiene](docs/repository-structure-and-hygiene.md)
- [Documentation and decision records](docs/)

## Suggested review path

1. Start with the [architecture overview](docs/architecture-overview.md).
2. Read the Go implementation in [platform-guardrail](platform-guardrail/).
3. Inspect the [security policy gate](security/policy-gate.py).
4. Review the [infrastructure plan guardrail](infra/plan_guardrail.py).
5. Read the [SLO guardrail](observability/slo_guardrail.py) and [DR verifier](dr-backup/).
6. Inspect the [Payment Core example](apps/payment-core/).
7. Open the workflow YAML and corresponding Actions logs to verify what ran.

## Scope and limitations

This repository demonstrates implementation and verification patterns. Source code, configuration and a successful CI run do not independently prove production deployment, live multi-cloud operation, regulatory compliance, production-scale resilience or a completed disaster-recovery exercise. External cloud accounts, clusters, identity providers and telemetry backends are outside the repository unless explicitly provisioned and evidenced.

Workflow results change over time. Use the linked GitHub Actions history and individual run logs as the source of truth rather than relying on a manually maintained claim of being "green".

---

<p align="center">
  <strong>Built as an inspectable platform-engineering portfolio.</strong><br />
  <a href="https://github.com/kunalnios44-ctrl">GitHub · kunalnios44-ctrl</a>
</p>
