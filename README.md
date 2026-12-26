# Enterprise Platform Mesh

A repository of platform-engineering components and verification examples: Go/Python guardrails, Terraform and Kubernetes configuration, security checks, observability configuration, a backup-report verifier, an eBPF traffic-control program, and a FastAPI payment prototype.

## CI status

[![Main CI](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/verify.yml)
[![Payment Core DevSecOps](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/payment-core-devsecops.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/workflows/payment-core-devsecops.yml)

The badges are live GitHub Actions workflow badges. The main CI workflow completed successfully on 2026-12-25: [run #51751991256](https://github.com/kunalnios44-ctrl/enterprise-platform-mesh/actions/runs/51751991256). The workflow verifies the Go platform guardrail, Terraform configuration, conditional eBPF compilation, and Kubernetes manifest checks. Additional security, Payment Core, backup/DR, container/GitOps, and multi-cloud workflows provide focused verification for their respective components; review each linked Actions run for its latest result.

## Architecture

The diagram shows the repository's platform components, verification paths, and integration points across cloud and Kubernetes environments.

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

## Component Verification Matrix

| Area | Repository evidence | Verification status |
|---|---|---|
| Main Go guardrail | Go source and tests in `platform-guardrail/`; main CI runs race tests, vet, and build. | **Implemented and CI-tested** in main CI run #51751991256. |
| Terraform checks | Terraform configuration under `deploy/terraform/`; main CI runs formatting, initialization, and validation. | **Configured and CI-tested** in main CI run #51751991256. |
| Payment Core API | FastAPI application, SQLite persistence, API-key authentication, IBAN/amount validation, idempotency logic, and pytest coverage. | **Implemented API prototype** with local request examples and automated tests. |
| Payment security checks | Bandit, pip-audit, Docker build, and container health-check steps in the Payment Core workflow. | **Verification workflow configured** for security scanning and container checks. |
| Python policy guardrails | Rollout, Terraform-plan, security, DR, and SLO policy evaluators with tests. | **Implemented evaluators** for structured policy inputs. |
| eBPF program and Go agent | `bpf/chaos_tc.c`, `cmd/agent/main.go`, and internal packages. | **Source implemented**; eBPF compilation is included conditionally in main CI. |
| Kubernetes, Helm, and GitOps | Kubernetes manifests, chart-related configuration, and GitOps files. | **Deployment configuration** organized for cluster integration. |
| Zero-Trust / OIDC / supply chain | Policy code, YAML configuration, and a dedicated workflow. | **Policy and workflow configuration** for identity, security, and supply-chain verification. |
| Observability | OpenTelemetry, Prometheus, and Grafana configuration plus the SLO evaluator. | **Observability configuration and policy evaluation** available for telemetry integration. |
| Backup and disaster recovery | DR report verifier, tests, and dedicated workflow. | **DR report verification** implemented for supplied backup and recovery evidence. |
| Multi-cloud infrastructure | Terraform modules and environment configuration. | **Infrastructure-as-code foundation** for AWS, Azure, and GCP integration. |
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

## Deployment & Cloud Integration Blueprint

The repository brings together Terraform infrastructure definitions, Kubernetes and Helm configuration, GitOps assets, security guardrails, and the Go/eBPF agent. These components can be integrated into deployment environments across AWS, Google Cloud Platform, and on-premises Kubernetes.

### 1. Provision cloud infrastructure with Terraform

Select the relevant environment and modules under `infra/` and `deploy/`, configure the provider credentials and environment-specific variables, then review the planned changes before applying them.

```bash
terraform fmt -check -recursive
terraform init
terraform validate
terraform plan
terraform apply
```

Use a separate state backend and scoped identity for each environment. Review the plan and required approvals before applying infrastructure changes.

### 2. Deploy Kubernetes and Helm configuration

Use the manifests and chart-related configuration in `platform/` and `deploy/` as the deployment layer. Set cluster-specific values, namespaces, service accounts, secrets, resource limits, and network policies before installing or upgrading workloads.

```bash
kubectl apply --dry-run=server -f <manifest-path>
helm lint <chart-path>
helm upgrade --install <release-name> <chart-path> --namespace <namespace> --create-namespace
```

The placeholders represent the chart, manifest, release, and namespace selected for the target environment.

### 3. Integrate the Go/eBPF agent

Build the agent and eBPF program for the target kernel and architecture, then deploy the agent using the cluster's approved workload configuration. Validate kernel compatibility, required capabilities, host access, TLS settings, and telemetry endpoints before enabling traffic-control attachment.

### 4. Connect security and observability controls

Integrate the repository's policy evaluators with the deployment pipeline. Configure identity federation, least-privilege permissions, image and dependency scanning, telemetry exporters, Prometheus scraping, Grafana dashboards, and SLO thresholds for each environment.

### 5. Verify each environment

Run the relevant GitHub Actions workflows, inspect Terraform plans, validate Kubernetes resources, and confirm service health and telemetry after deployment. Keep deployment credentials and environment-specific configuration outside the repository.

The deployment blueprint provides an integration path for the checked-in infrastructure and platform components. Actual provisioning and rollout are performed against the target cloud accounts and Kubernetes clusters.