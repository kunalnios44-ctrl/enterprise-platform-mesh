<!-- ENTERPRISE PLATFORM MESH | ENGINEERING PORTFOLIO -->

<p align="center">
  <img src="./assets/enterprise-platform-mesh-banner.svg" width="100%" alt="Enterprise Platform Mesh banner" />
</p>

<h1 align="center">Enterprise Platform Mesh</h1>
<p align="center"><strong>Cloud Infrastructure • Platform Engineering • DevSecOps • Cloud Security</strong></p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml"><img src="https://img.shields.io/github/actions/workflow/status/kunalnios44-ctrl/enterprise-platform-mesh/verify.yml?branch=main&style=for-the-badge&label=VERIFY%20CI" alt="Verify CI status"></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main"><img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/enterprise-platform-mesh?style=for-the-badge" alt="Last commit"></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs"><img src="https://img.shields.io/badge/ARCHITECTURE-19%20ADRs-7C3AED?style=for-the-badge" alt="Architecture decision records"></a>
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions"><img src="https://img.shields.io/badge/CI%2FCD-LIVE%20EVIDENCE-2563EB?style=for-the-badge&logo=githubactions&logoColor=white" alt="CI CD evidence"></a>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh">Repository</a> •
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions">GitHub Actions</a> •
  <a href="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs">Architecture Decisions</a>
</p>

---

## Overview

Enterprise Platform Mesh is a modular platform-engineering project that brings infrastructure automation, Kubernetes guardrails, DevSecOps checks, observability and recovery verification into one inspectable repository.

It demonstrates how a code change moves through automated checks, platform security controls, workload deployment and operational verification.

## Architecture at a glance

The architecture is organized into four connected layers:

1. **Delivery:** GitHub Actions builds, tests and runs configured security and policy checks.
2. **Platform control and security:** Go policy logic, Kubernetes admission/access controls and supply-chain checks help block unsafe configurations and unverified artifacts.
3. **Infrastructure and workloads:** Terraform defines infrastructure; Kubernetes manages containerized workloads; the FastAPI Payment Core is an example application protected by platform controls.
4. **Operations:** OpenTelemetry, Prometheus and Grafana provide visibility; SLO and backup/DR checks exercise reliability and recovery expectations.

### End-to-end platform flow

~~~text
Code change
    |
    v
GitHub Actions: build + test + security checks
    |
    v
Zero-Trust and policy gates
    |
    v
Artifact integrity / signing checks
    |
    v
Terraform infrastructure + Kubernetes controls
    |
    v
Containerized application workloads
    |
    v
OpenTelemetry -> Prometheus -> Grafana
    |
    v
SLO + Backup + Disaster Recovery verification
~~~

**In short:** validate the change → enforce rules → run workloads → observe behaviour → verify recovery.

## Docker vs Kubernetes — visual walkthrough

<p align="center">\n  <video src="https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/raw/refs/heads/main/assets/VID_20261206_131259.mp4" controls width="100%" preload="metadata"></video>\n</p>

The walkthrough compares the two roles:

| Docker | Kubernetes |
|---|---|
| Builds images and runs containers on a machine | Orchestrates containerized workloads across a cluster |
| Uses Dockerfiles, images, volumes and networks | Uses Pods, Deployments, Services and cluster control-plane components |
| Focuses on packaging and container runtime | Focuses on scheduling, desired state and service-level traffic routing |

**Easy way to remember:** Docker packages and runs containers; Kubernetes coordinates workloads across machines. Kubernetes can use different container runtimes, so it is not simply a replacement for Docker.

## Core components

| Area | Implementation focus |
|---|---|
| Platform Guardrails | Go policy engine, policy tests and platform enforcement logic |
| Kubernetes Security | Admission controls, TLS, ServiceAccount, namespace and OIDC/RBAC guardrails |
| Zero-Trust CI/CD | Automated security and policy gates in GitHub Actions |
| Supply-chain Security | Container integrity, signing and attestation checks |
| Linux Network Resilience | eBPF / Traffic Control implementation in C |
| Platform Agent | Go-based agent for platform/control operations |
| Infrastructure as Code | Terraform / HCL configuration and validation |
| Observability | OpenTelemetry, Prometheus and Grafana |
| SRE and Recovery | SLO checks, backup verification and disaster-recovery validation |
| Payment Core | FastAPI prototype with API-key authentication, EU-region allowlist, IBAN validation, idempotency and security tests |

## CI/CD and verification

The repository includes workflows for:

- Go formatting, static analysis, tests and builds (verify.yml)
- Zero-Trust policy verification
- Backup and disaster-recovery verification
- Payment Core security testing
- Container signing and GitOps checks
- Multi-cloud observability checks

**Inspect the evidence:** [Workflow runs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions) · [Commit history](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/commits/main)

A successful workflow means the checks configured for that run passed. Review the individual logs for the exact verification scope.

## Technology stack

<p align="center">
  <img src="https://skillicons.dev/icons?i=python,go,c,linux,docker,kubernetes,terraform,aws,azure,githubactions,prometheus,grafana" alt="Technology stack icons">
</p>

| Technology | Role |
|---|---|
| Go | Platform agent and policy logic |
| Python | FastAPI workload and security testing |
| C / eBPF | Linux network and Traffic Control logic |
| Docker / Kubernetes | Container packaging, runtime and orchestration |
| Terraform | Infrastructure as Code |
| AWS / Azure | Cloud infrastructure patterns |
| GitHub Actions | CI/CD and automated verification |
| OpenTelemetry / Prometheus / Grafana | Telemetry, metrics and dashboards |

## Repository structure

~~~text
enterprise-platform-mesh/
├── .github/workflows/      # CI/CD and verification workflows
├── apps/payment-core/      # Security-focused FastAPI workload
├── bpf/                    # eBPF / Traffic Control code
├── cmd/agent/              # Go platform agent
├── deploy/                 # Kubernetes controls and deployment
├── docs/                   # Architecture Decision Records (ADR-001–ADR-019)
├── dr-backup/              # Backup and recovery verification
├── infra/                  # Terraform / infrastructure code
├── internal/               # Internal policy implementation
├── observability/          # Telemetry and monitoring
├── platform-guardrail/     # Platform policy and guardrails
├── security/               # Zero-Trust and supply-chain controls
└── tools/                  # Engineering utilities
~~~

## Architecture decisions

The repository contains **19 Architecture Decision Records (ADRs)** covering engineering decisions around Zero Trust, supply-chain security, disaster recovery, SLOs, artifact controls, secretless authentication, immutable artifacts, canary safety, least-privilege access and operational visibility.

[Read the ADRs](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/tree/main/docs)

## Engineering approach

**Build → Test → Verify → Observe → Recover**

The emphasis is on implementation that can be inspected: source code, tests, workflow definitions, run logs, infrastructure configuration and architecture decisions.

## Scope and status

This is an actively developed engineering portfolio project. Repository code and CI results demonstrate the implementation and the checks that have been run; they do not, by themselves, establish production readiness, regulatory compliance, production-scale resilience or live multi-region availability.

The Payment Core is an engineering prototype, not a production financial service.

---

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl">GitHub Profile: kunalnios44-ctrl</a>
</p>
