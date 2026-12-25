# Enterprise Platform Mesh

A repository of platform-engineering components and verification examples: Go/Python guardrails, Terraform and Kubernetes configuration, security checks, observability configuration, a backup-report verifier, an eBPF traffic-control program, and a FastAPI payment prototype.

> **Scope:** This repository is not a single deployed platform service. Source code, configuration, CI evidence, and live cloud operations are different kinds of proof. This README labels them separately and does not claim that external cloud infrastructure or production services are running.

## CI status

[![Main CI](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml)
[![Payment Core DevSecOps](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/payment-core-devsecops.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/payment-core-devsecops.yml)

The badges are live GitHub Actions workflow badges, not manually maintained status labels. A badge reflects the latest applicable workflow run; inspect the linked run for the commit, job, and individual step results. The main CI run on 2026-12-25 completed successfully: [run #51751991256](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/51751991256). The Payment Core workflow has a recorded failed run in its history: [run #48950632251](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/48950632251); pytest failed and later scan/build/smoke-test steps were skipped in that run. Do not interpret a successful main CI run as proof that every manually dispatched or path-filtered workflow passed.

## Architecture

The diagram separates implemented repository components from external systems that require deployment and configuration. The arrows from CI to the checks describe verification paths, not a claim that all components call one another at runtime.

```mermaid
flowchart TB
    DEV["Developer change"] --> GIT["Git repository / main"]
    GIT --> CI["GitHub Actions"]

    CI --> GO["Go platform-guardrail"]
    CI --> PY["Python policy checks"]
    CI --> PAY["Payment Core tests / image build"]
    CI --> TF["Terraform formatting / validation"]
    CI --> BPF["eBPF compile check (conditional)"]

    PY --> ROLL["platform rollout guardrail"]
    PY --> SEC["security policy gate"]
    PY --> INFRA["Terraform plan guardrail"]
    PY --> DR["DR report verifier"]
    PY --> SLO["SLO guardrail"]

    GO --> RESULT["Exit status and CI evidence"]
    ROLL --> RESULT
    SEC --> RESULT
    INFRA --> RESULT
    DR --> RESULT
    SLO --> RESULT
    PAY --> RESULT
    TF --> RESULT
    BPF --> RESULT

    AGENT["cmd/agent"] --> KERNEL["internal kernel / admission packages"]
    KERNEL --> EBPF["bpf/chaos_tc.c"]
    AGENT --> OBS["/stats endpoint"]
    OBS -. "requires runtime telemetry integration" .-> OTEL["OpenTelemetry / Prometheus / Grafana config"]

    PLATFORM["Helm / GitOps / Kubernetes manifests"] -. "deployment configuration" .-> CLUSTER["External Kubernetes cluster"]
    TF -. "provisioning configuration" .-> CLOUD["External cloud account"]
    DR -. "validates supplied report; does not create backup" .-> BACKUP["External backup system"]
```

### Request path: Payment Core

The implemented Payment Core example is a separate FastAPI application. A request to `POST /api/v1/pay` is authenticated with `X-API-Key`, validated by the Pydantic request model (including IBAN structure/checksum and amount bounds), checked against the configured EU region allowlist, and stored in SQLite using an idempotency-key primary key. This is application-level behaviour; it is not a payment network, bank integration, settlement service, or deployed Zero-Trust gateway.

## Payment API: local request and response contract

### Start locally

Run from the repository root:

```bash
cd apps/payment-core
python -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
export PAYMENT_API_KEY='local-development-key'
export SERVER_REGION='eu-north-1'
export DB_PATH='./transactions.db'
uvicorn main:app --host 127.0.0.1 --port 8000
```

In a second terminal, submit a request using the test IBANs already used by the repository tests:

```bash
curl -i -X POST http://127.0.0.1:8000/api/v1/pay \
  -H 'Content-Type: application/json' \
  -H 'X-API-Key: local-development-key' \
  -H 'Idempotency-Key: demo-payment-0001' \
  -d '{
    "sender_iban": "DE89370400440532013000",
    "receiver_iban": "NL91ABNA0417164300",
    "amount_eur": "250.75"
  }'
```

The route returns HTTP `200` for a newly stored payment. The response includes a generated transaction ID and UTC timestamp, so those two values vary on each new idempotency key. Response shape (illustrative dynamic fields, not a captured production transaction):

```json
{
  "message": "Payment processed securely",
  "transaction": {
    "tx_id": "<generated-uuid>",
    "sender_iban": "DE89370400440532013000",
    "receiver_iban": "NL91ABNA0417164300",
    "amount_eur": "250.75",
    "status": "COMPLETED",
    "created_at": "<utc-timestamp>"
  }
}
```

### Authentication denial (401)

Use an incorrect key to exercise the authentication dependency:

```bash
curl -i -X POST http://127.0.0.1:8000/api/v1/pay \
  -H 'Content-Type: application/json' \
  -H 'X-API-Key: incorrect-key' \
  -H 'Idempotency-Key: demo-payment-denied-01' \
  -d '{
    "sender_iban": "DE89370400440532013000",
    "receiver_iban": "NL91ABNA0417164300",
    "amount_eur": "250.75"
  }'
```

The implemented authentication handler returns HTTP `401` with this detail:

```json
{
  "detail": "Unauthorized: Invalid API Key"
}
```

If `SERVER_REGION` is set to a value outside the four configured EU regions (`eu-north-1`, `eu-west-1`, `eu-central-1`, `eu-south-1`), the payment handler returns HTTP `403` with a Data Residency Policy detail. These examples describe the checked-in handler and tests; run them locally to observe the actual HTTP exchange. They are not claims of a publicly reachable live API.

### Payment Core tests

```bash
cd apps/payment-core
python -m pip install -r requirements.txt
pytest -v
```

The checked-in test module covers valid payment, invalid API key, invalid IBAN checksum, amount boundaries, idempotent replay, non-EU region rejection, concurrent same-key requests, and the health endpoint. The historical failed Actions run linked above means the workflow must be rerun and inspected before claiming the complete Payment Core CI pipeline is currently green.

## Quick start: Go platform guardrail

The Go guardrail is a standalone command in `platform-guardrail/`:

```bash
cd platform-guardrail
go test -race ./...
go vet ./...
go build ./...
go run . -config config.json
```

The Go verification commands above match the main CI workflow. The configuration guardrail validates a bounded JSON configuration and evaluates environment, region, replica, least-privilege, and DR-related fields.

## Interview control center: key ADRs

The 12 core ADRs below record repository decisions and their implementation boundaries. Proposed decisions remain labelled as proposed; documentation is not proof of live deployment.

| ADR | Decision in one line | Document |
|---|---|---|
| ADR-001 | Strict bounded JSON input and distinct pass, policy-failure, and runtime-error exit codes. | [Guardrail input and exit-code contract](docs/adr-001-guardrail-exit-contracts.md) |
| ADR-002 | Evaluate OIDC readiness, least privilege, scans, signature verification, and digest pinning. | [Zero-Trust supply chain](docs/adr-002-zero-trust-supply-chain.md) |
| ADR-003 | Verify supplied backup reports and evaluate SLO thresholds. | [DR and SLO gates](docs/adr-003-dr-rpo-and-slo-gates.md) |
| ADR-004 | Run repository verification and tests before considering changes verified. | [CI verification gates](docs/adr-004-ci-artifact-and-test-gates.md) |
| ADR-005 | Evaluate Terraform plan deletion, exposure, encryption, and ingress risks. | [Infrastructure blast-radius guardrails](docs/adr-005-multi-cloud-blast-radius-and-drift.md) |
| ADR-008 | Emit actionable guardrail outcomes and preserve operational decisions in version control. | [Auditability and traceability](docs/adr-008-telemetry-and-audit-traceability.md) |
| ADR-009 | Prefer federated identity and fail closed on missing required credentials. | [Federated authentication](docs/adr-009-secretless-auth-and-least-privilege.md) |
| ADR-016 | Evolve schemas compatibly and reject invalid contract input explicitly. | [Backward compatibility](docs/adr-016-zero-downtime-migrations-and-backward-compatibility.md) |
| ADR-019 | Keep workflow and Kubernetes permissions scoped to required actions. | [IAM and RBAC boundaries](docs/adr-019-least-privilege-iam-and-rbac-boundaries.md) |
| ADR-020 | Check selected unsafe ingress patterns; workload segmentation remains proposed. | [Network segmentation](docs/adr-020-network-segmentation-and-ingress-policy.md) |
| ADR-022 | Use durable unique idempotency keys and return stored outcomes for retries. | [Database integrity and idempotency](docs/adr-022-database-integrity-and-idempotent-processing.md) |
| ADR-023 | Use versioned routes, boundary validation, and predictable HTTP errors. | [API contracts and error semantics](docs/adr-023-api-contract-versioning-and-error-semantics.md) |


## Codebase map

| Path | What is actually stored there |
|---|---|
| `.github/workflows/` | Six GitHub Actions workflow definitions for main CI, Payment Core, Zero-Trust checks, DR readiness, container/GitOps tooling, and multi-cloud/observability checks. |
| `apps/payment-core/` | FastAPI payment prototype, SQLite persistence, request validation, tests, requirements, and Dockerfile. |
| `bpf/` | `chaos_tc.c`, an eBPF TC egress traffic-control program with policy and per-CPU statistics maps. |
| `cmd/agent/` | Go agent entry point that loads/attaches the eBPF object and serves HTTPS health, validation, and stats endpoints. |
| `internal/` | Go internal admission and kernel packages imported by the agent. |
| `platform-guardrail/` | Go configuration guardrail, sample config, and Go tests. |
| `platform/` | Platform catalog and rollout/GitOps/Helm-related configuration and policy code. |
| `infra/` | Terraform environments/modules and a Terraform-plan policy evaluator with tests. |
| `deploy/` | Kubernetes and Terraform deployment configuration. |
| `security/` | Python policy gate, tests, and Kubernetes/Zero-Trust/supply-chain policy manifests. |
| `dr-backup/` | Backup/DR report verifier, policy/configuration files, Dockerfile, and tests. |
| `observability/` | SLO guardrail and tests plus OpenTelemetry, Prometheus, and Grafana configuration. |
| `docs/` | Architecture documents, operational runbook, repository guidance, and ADRs. |
| `tools/` | Repository engineering utilities. |
| `assets/` | Repository assets and walkthrough media. |

## Honest implementation status

"Implemented" below means code or configuration exists in the repository. "CI-tested" is limited to the named workflow steps and the run linked above. "Blueprint/configuration" means manifests or design files exist but require external services or deployment to operate.

| Area | Repository evidence | Status and boundary |
|---|---|---|
| Main Go guardrail | Go source and tests in `platform-guardrail/`; main CI runs race tests, vet, and build. | **Implemented; CI-tested** in main CI run #51751991256. |
| Terraform checks | Terraform configuration under `deploy/terraform/`; main CI runs fmt, init, and validate. | **Configured; CI-tested** for the checked-in Terraform directory in that run. Does not prove cloud resources were provisioned. |
| Payment Core API | FastAPI source, SQLite transaction table, API-key dependency, IBAN/amount validation, idempotency logic, pytest tests. | **Implemented prototype.** Historical Payment Core workflow run #48950632251 failed at pytest; later steps were skipped. Not production payment processing. |
| Payment security scan and Docker smoke test | Bandit, pip-audit, Docker build and health check steps in Payment Core workflow. | **Workflow configured; not evidenced as passed** by the cited failed run. |
| Python policy guardrails | Rollout, Terraform plan, security, DR and SLO policy evaluators with tests. | **Implemented as standalone evaluators.** They assess supplied input; they do not automatically fetch live infrastructure or telemetry. |
| eBPF program and Go agent | `bpf/chaos_tc.c`, `cmd/agent/main.go`, and internal packages. | **Source implemented.** Main CI compiles eBPF only if the expected source file exists; the cited run's conditional step succeeded. This does not prove a live agent is attached to a production interface. |
| Kubernetes, Helm and GitOps | Manifests, chart and GitOps configuration. | **Configuration/blueprint.** Main CI checks one manifest's presence; no live cluster deployment is claimed. |
| Zero-Trust / OIDC / supply chain | Policy code and YAML plus manually dispatched workflow. | **Policy implementation and configuration.** Live identity-provider enforcement, image signing, and cluster-wide admission require external integration and successful relevant runs. |
| Observability | OTel, Prometheus, Grafana configuration and SLO evaluator. | **Configuration + evaluator.** No live metrics backend or achieved production SLO is claimed. |
| Backup and disaster recovery | DR report verifier and tests; manual workflow checks Python syntax and repository layout. | **Verifier implemented.** The manual workflow is a readiness/layout check, not a backup creation or restore drill. |
| Multi-cloud infrastructure | Terraform modules and environment configuration. | **Infrastructure configuration.** No AWS/Azure/GCP environment is claimed as provisioned. |

## Workflow trigger map

| Workflow | Trigger | Scope |
|---|---|---|
| `verify.yml` | Push / pull request to `main` | Go guardrail tests/vet/build, Terraform checks, conditional eBPF compile, Kubernetes manifest presence. |
| `payment-core-devsecops.yml` | Payment Core path changes and workflow changes | pytest, Bandit, pip-audit, Docker build and container health smoke check. |
| `ci-zero-trust-gate.yml` | Manual dispatch | Security and policy verification steps defined by the workflow. |
| `backup-dr-verification.yml` | Manual dispatch | Platform Python syntax and DR repository-layout readiness; not a restore drill. |
| `container-signing-gitops.yml` | Manual dispatch | Container/GitOps tooling and configuration checks; not proof of image publication or cluster rollout. |
| `multi-cloud-observability-sync.yml` | Manual dispatch | Platform syntax and Terraform validation when applicable; not live cloud or telemetry synchronization. |

For current results, use the [Actions page](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions) and inspect each workflow run's commit, job, and step conclusions.

## Explicit non-goals and limitations

This repository does not, by itself, demonstrate:
- a production deployment across AWS, Azure, or Google Cloud;
- a running multi-cluster Kubernetes platform or active GitOps reconciliation;
- live OIDC/IAM integration or cluster-wide admission enforcement;
- a completed backup restore drill or measured production RPO;
- live production telemetry or achieved SLOs;
- a production payment service, bank connectivity, settlement, or regulatory certification;
- successful completion of every workflow simply because one main CI run passed.

The distinction between source code, configuration, automated test evidence, and live operations is intentional. Update this README when implementation or workflow evidence changes.
