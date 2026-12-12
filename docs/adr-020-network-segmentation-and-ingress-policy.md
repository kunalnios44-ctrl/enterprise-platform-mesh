# ADR-020: Network Segmentation and Explicit Ingress Policy

- **Status:** Proposed

## Context
Identity controls do not prevent accidental exposure when network paths are broader than the service requires. Shared networks, permissive ingress rules and undocumented exceptions make it difficult to understand which workloads can reach sensitive endpoints.

## Decision
Use restrictive network boundaries where the platform supports them, then add explicit service-to-service and ingress allowances. Each exception should identify its source, destination, protocol, port, owner and operational purpose. Administrative and data-store ports must not be exposed to broad public ranges. Public ingress is a deliberate exposure decision, not a side effect of a default configuration.

## Alternatives
Allow-all rules reduce initial configuration work but weaken isolation. A deny-all baseline without a dependency inventory can break legitimate traffic. The chosen approach pairs a restrictive baseline with narrowly scoped, reviewable exceptions.

## Consequences
Network access becomes easier to reason about and audit. Service owners must maintain dependency information and test policy changes before rollout.

## Evidence and limits
The infrastructure plan guardrail detects a defined broad-CIDR and sensitive-port combination. That check is not proof that every live network or Kubernetes namespace enforces default-deny policy.

## Review triggers
Review when service topology, ingress controllers, exposed ports or network boundaries change.