<div align="center">

# Enterprise Platform Mesh

**Cloud Platform Engineering · DevSecOps · Kubernetes Security · Zero Trust · Resilience Engineering**

<br>

![AWS](https://img.shields.io/badge/AWS-232F3E?style=for-the-badge&logo=amazonaws&logoColor=white)
![Azure](https://img.shields.io/badge/Azure-0078D4?style=for-the-badge&logo=microsoftazure&logoColor=white)
![Python](https://img.shields.io/badge/Python-3776AB?style=for-the-badge&logo=python&logoColor=white)
![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![C](https://img.shields.io/badge/C-A8B9CC?style=for-the-badge&logo=c&logoColor=black)

<br>

![Terraform](https://img.shields.io/badge/Terraform-844FBA?style=for-the-badge&logo=terraform&logoColor=white)
![HCL](https://img.shields.io/badge/HCL-623CE4?style=for-the-badge&logo=terraform&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white)
![Helm](https://img.shields.io/badge/Helm-0F1689?style=for-the-badge&logo=helm&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)

<br>

![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-CI%2FCD-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?style=for-the-badge&logo=prometheus&logoColor=white)
![Grafana](https://img.shields.io/badge/Grafana-F46800?style=for-the-badge&logo=grafana&logoColor=white)
![OpenTelemetry](https://img.shields.io/badge/OpenTelemetry-000000?style=for-the-badge&logo=opentelemetry&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-FCC624?style=for-the-badge&logo=linux&logoColor=black)

<br>

**PLATFORM**

`Kubernetes Runtime Guardrails` · `Admission Webhook` · `Go Agent & Controller`
· `OIDC` · `RBAC` · `Policy Enforcement` · `Rollout Validation`

**SECURITY & SUPPLY CHAIN**

`Zero Trust` · `Container Signing` · `Supply-Chain Attestations`
· `Secretless Authentication` · `Least Privilege` · `Dependency Verification`
· `Artifact Integrity` · `Admission Policies`

**CLOUD & INFRASTRUCTURE**

`Terraform IaC` · `HCL` · `Multi-Cloud Controls`
· `AWS` · `Azure` · `Configuration Drift` · `Plan Verification` · `GitOps`

**RESILIENCE & OBSERVABILITY**

`eBPF / TC` · `Network Resilience` · `Packet Policy`
· `Prometheus` · `Grafana` · `OpenTelemetry` · `SLO Verification`
· `Backup & Disaster Recovery`

**APPLICATION SECURITY**

`Payment Core` · `Idempotency` · `Monetary Value Handling`
· `IBAN Validation` · `EU Region Controls` · `Application Testing`
· `Container Security`

<br>

`Infrastructure as Code` · `Security Gates` · `Runtime Guardrails`
· `CI/CD Verification` · `Artifact Integrity` · `Operational Readiness`

</div>
Enterprise Platform Mesh

Cloud Platform Engineering • DevSecOps • Kubernetes Security • Infrastructure Automation • Resilience

Enterprise Platform Mesh is an open-source platform engineering project focused on building and verifying security, resilience, and delivery controls around cloud-native workloads.

The repository brings together Kubernetes runtime guardrails, Zero Trust controls, software supply-chain verification, Terraform-based infrastructure configuration, eBPF network resilience, observability, disaster-recovery checks, and a payment-oriented application workload.

The goal is not to present a single application in isolation. The project is structured as an engineering platform where infrastructure, workloads, security controls, CI/CD, and operational verification are treated as connected parts of the same system.

---

Engineering Focus

The project concentrates on six areas:

- Kubernetes platform guardrails
- Zero Trust and software supply-chain security
- Infrastructure as Code and multi-cloud controls
- Network resilience using Linux eBPF
- Observability, SLO verification, and operational checks
- Backup, disaster recovery, and application security

---

Architecture

                         Developer Change
                                │
                                ▼
                       ┌──────────────────┐
                       │   GitHub / PR    │
                       └────────┬─────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │   GitHub Actions │
                       │   CI / Security  │
                       └────────┬─────────┘
                                │
                     ┌──────────┴──────────┐
                     ▼                     ▼
              ┌──────────────┐      ┌───────────────┐
              │ CI Validation│      │ Security Gates│
              └──────┬───────┘      └───────┬───────┘
                     │                      │
                     └──────────┬───────────┘
                                ▼
                     ┌────────────────────┐
                     │ Platform Guardrails│
                     │ Policy / RBAC / IAM│
                     └─────────┬──────────┘
                               │
                               ▼
                    ┌─────────────────────┐
                    │ Kubernetes Workloads│
                    └──────────┬──────────┘
                               │
              ┌────────────────┼────────────────┐
              ▼                ▼                ▼
       ┌────────────┐   ┌─────────────┐  ┌─────────────┐
       │ Go Agent / │   │ Payment Core│  │ Observability│
       │ Controller │   │ Application  │  │ Prometheus / │
       └─────┬──────┘   └─────────────┘  │ Grafana / OTEL│
             │                           └─────────────┘
             ▼
       ┌──────────────┐
       │ Linux eBPF   │
       │ TC Networking│
       └──────────────┘

        Terraform / Infrastructure Controls
                         │
                         ▼
                Cloud / Platform Resources

        Backup + DR + SLO Verification
                         │
                         ▼
                  Recovery Validation

---

Repository Structure

enterprise-platform-mesh/
│
├── .github/
│   └── workflows/
│       └── CI/CD and verification workflows
│
├── apps/
│   └── payment-core/
│
├── bpf/
│   └── chaos_tc.c
│
├── cmd/
│   └── agent/
│
├── deploy/
│
├── docs/
│
├── dr-backup/
│
├── infra/
│
├── internal/
│
├── observability/
│
├── platform/
│
├── platform-guardrail/
│
├── security/
│
├── tools/
│
└── README.md

The repository is intentionally split by engineering responsibility rather than keeping infrastructure, application code, security controls, and operational tooling in a single directory.

---

Platform Guardrails

The platform guardrail layer provides verification and policy controls around infrastructure and Kubernetes workloads.

Current areas include:

- Kubernetes runtime policies
- Policy validation
- Terraform plan verification
- Rollout validation
- SLO evaluation
- OIDC configuration
- RBAC controls
- Zero Trust configuration
- Configuration-drift controls

The purpose of these controls is to make security and operational requirements part of the delivery process rather than relying only on manual review.

---

Kubernetes Security

The Kubernetes layer includes runtime and admission-oriented controls for platform workloads.

Key areas include:

- Runtime guardrail manifests
- Admission webhook
- ServiceAccount configuration
- Namespace security boundaries
- Policy enforcement
- Workload validation
- Chaos resilience agent deployment

The repository also contains supporting components for enforcing platform-level security decisions before and during workload execution.

---

Zero Trust and Supply Chain Security

The security layer focuses on reducing implicit trust between source code, build systems, artifacts, and runtime workloads.

Implemented areas include:

- Zero Trust CI gates
- Container signing
- Supply-chain attestations
- Artifact integrity checks
- Dependency verification
- Admission policies
- Least-privilege access
- Secretless authentication design

The intended model is:

Source
  │
  ▼
Build
  │
  ▼
Tests
  │
  ▼
Security Verification
  │
  ▼
Signed Artifact
  │
  ▼
Policy Verification
  │
  ▼
Kubernetes Admission
  │
  ▼
Runtime

This creates a verification path from source changes through deployment rather than treating container security as a separate final step.

---

Linux eBPF Network Resilience

The "bpf/chaos_tc.c" component provides Linux Traffic Control based packet processing.

The current implementation covers areas such as:

- TC egress processing
- IPv4 inspection
- TCP inspection
- Destination-port policy lookup
- Configurable packet-drop behaviour
- TCP control-flag protection
- Policy statistics

The Go agent and controller components provide supporting functionality for managing resilience policies.

The eBPF component is intended for controlled resilience and policy testing. It should not be treated as proof of production network effectiveness without validation in an appropriate Linux environment.

---

Platform Agent

The Go-based platform components provide the control-plane side of the repository.

The platform agent/controller area is responsible for supporting:

- Resilience policy management
- Platform verification
- Runtime control integration
- Operational policy handling

The implementation is separated from the eBPF datapath so that policy management and packet-level processing remain distinct concerns.

---

Infrastructure as Code

The "infra/" area contains Terraform and infrastructure configuration used to model platform resources and verification controls.

The infrastructure work focuses on:

- Terraform configuration
- Plan verification
- Infrastructure policy checks
- Multi-cloud configuration patterns
- Deployment configuration
- Infrastructure drift considerations

Infrastructure changes are intended to pass through the same verification philosophy as application changes.

---

Observability

The observability layer provides the monitoring and telemetry side of the platform.

Current components include:

- Prometheus
- Grafana
- OpenTelemetry Collector
- Telemetry sampling guardrails
- SLO verification

The objective is to make operational behaviour measurable rather than relying only on deployment success.

A simplified flow is:

Workloads
    │
    ▼
Telemetry
    │
    ▼
OpenTelemetry
    │
    ├──────────────► Metrics
    │                   │
    │                   ▼
    │              Prometheus
    │                   │
    │                   ▼
    │                Grafana
    │
    ▼
SLO / Operational Verification

---

Backup and Disaster Recovery

The "dr-backup/" area covers backup and recovery verification.

The project includes work around:

- Backup verification
- Recovery objectives
- Disaster-recovery checks
- Operational readiness
- Recovery validation

The repository treats backup creation and recovery verification as separate concerns.

A backup that exists but has never been tested should not automatically be considered a verified recovery mechanism.

---

Payment Core

The "apps/payment-core/" application provides a workload through which platform and security controls can be exercised.

Documented areas include:

- Payment processing
- Idempotency
- Monetary value handling
- IBAN validation
- EU-region restrictions
- Application testing
- Container security

The application is used as an engineering workload inside the platform rather than being presented as a production financial service.

Production financial deployment would require additional environment, compliance, operational, and security validation.

---

CI/CD

GitHub Actions provides the repository's automated verification layer.

The workflows cover areas including:

- Platform verification
- Zero Trust checks
- Container signing and GitOps
- Multi-cloud observability
- Backup and disaster recovery
- Payment Core security
- Repository verification

The workflow design follows a simple principle:

Change
  ↓
Validate
  ↓
Test
  ↓
Security Checks
  ↓
Policy Checks
  ↓
Artifact / Deployment Verification

Workflow results can be reviewed through the repository's GitHub Actions interface.

---

GitOps and Container Integrity

The repository includes container signing and GitOps-oriented controls.

The intended delivery model is:

Code
 ↓
Build
 ↓
Test
 ↓
Security Verification
 ↓
Container Image
 ↓
Signing / Attestation
 ↓
Policy Verification
 ↓
GitOps Promotion
 ↓
Kubernetes

The purpose is to establish artifact provenance and prevent an unverified image from becoming an accepted deployment artifact.

---

Architecture Decision Records

The repository contains ADR-001 through ADR-019.

The ADRs document engineering decisions covering areas such as:

- Guardrail validation
- Zero Trust supply chain
- Disaster recovery and SLOs
- CI verification
- Multi-cloud infrastructure
- Failure isolation
- Release promotion
- Telemetry and auditability
- Secretless authentication
- Immutable artifacts
- Progressive delivery
- Capacity management
- Dependency hygiene
- Incident response
- Configuration management
- Least-privilege IAM and RBAC

The ADRs are kept alongside the implementation so that architectural decisions remain traceable to the engineering work.

---

Technology Stack

Technology| Role
Python| Automation, policy checks and testing
Go| Platform agent and controller components
C| eBPF network processing
HCL / Terraform| Infrastructure as Code
Docker| Containerization
Kubernetes| Workload orchestration
GitHub Actions| CI/CD and automated verification
Prometheus| Metrics
Grafana| Monitoring and dashboards
OpenTelemetry| Telemetry collection
GitOps tooling| Deployment and promotion controls

---

Validation

The repository contains automated workflows and component-specific tests.

Basic repository checks:

git status
git diff --check

Component-specific validation depends on the area being changed and the tooling required by that component.

For example:

Application change
    → application tests
    → container checks
    → security checks

Infrastructure change
    → Terraform validation
    → policy checks
    → plan verification

Kubernetes change
    → manifest validation
    → policy verification
    → runtime-related checks

Security change
    → policy tests
    → dependency checks
    → artifact verification

---

Engineering Principles

This repository follows a few practical engineering principles:

Security as a delivery control

Security checks should happen during development and CI/CD, not only after deployment.

Least privilege

Identity, permissions, service accounts, and workload access should be restricted to what is required.

Immutable artifacts

Deployment artifacts should be identifiable and verifiable before they reach a runtime environment.

Observable systems

A system should expose enough telemetry to understand its operational behaviour.

Recovery must be verified

Backup configuration alone is not sufficient. Recovery procedures need verification.

Infrastructure should be reproducible

Infrastructure configuration should be represented as code and validated before changes are promoted.

Architecture decisions should be traceable

Important engineering decisions should have documented reasoning rather than existing only in commit history.

---

Current Development Status

This is an actively developed engineering project.

The repository contains implemented components, automated verification workflows, infrastructure/security configuration, and architecture documentation.

A successful CI run means that the configured checks for that workflow passed.

It does not by itself prove:

- production readiness
- multi-region availability
- real-world disaster-recovery performance
- complete runtime security effectiveness
- compliance with a specific financial or regulatory framework
- production-scale network resilience

Those claims require environment-level testing and independent validation.

---

What This Project Demonstrates

The repository is designed to demonstrate practical experience across several connected areas of cloud platform engineering:

Linux
  │
  ├── eBPF / Network Resilience
  │
  ▼
Kubernetes
  │
  ├── Runtime Guardrails
  ├── Admission Controls
  └── Workload Security
  │
  ▼
CI/CD
  │
  ├── Testing
  ├── Security Gates
  ├── Supply Chain
  └── Artifact Verification
  │
  ▼
Infrastructure
  │
  └── Terraform / Multi-Cloud Controls
  │
  ▼
Operations
  │
  ├── Prometheus
  ├── Grafana
  ├── OpenTelemetry
  └── SLO Verification
  │
  ▼
Resilience
  │
  └── Backup / Disaster Recovery

The main focus is not a single technology. It is the integration of infrastructure, security, delivery, runtime controls, observability, and recovery into one engineering model.

---

Repository

GitHub:

https://github.com/kunalnios44-ctrl/enterprise-platform-mesh

Profile:

https://github.com/kunalnios44-ctrl
emial, ✉️ kunalnios44@gmail.com
---

Author

Kunal Kashyap

Cloud Infrastructure • Platform Engineering • DevSecOps

---

Project Scope

This repository is intended as an engineering and learning project demonstrating cloud platform, DevSecOps, Kubernetes security, infrastructure automation, and resilience patterns.

Production adoption would require environment-specific threat modelling, security review, performance testing, operational ownership, compliance assessment, and controlled deployment validation.
