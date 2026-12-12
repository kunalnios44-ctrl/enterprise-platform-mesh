# ADR-017: Keep Environment Boundaries Explicit and Resource Limits Contextual

- **Status:** Accepted
- **Decision area:** Environment separation and resource governance

## Context

Development, staging and production have different risk profiles. Shared credentials, namespaces, state files or resource budgets can allow a test operation to affect production or let one workload consume resources intended for another. A label alone does not create isolation; the boundary must be enforced by identity, configuration and infrastructure.

## Decision

Require environment context to be explicit in configuration and deployment inputs. Keep environment-specific Terraform configuration and variables separated. Scope credentials, state and deployment permissions to the intended environment. Use namespace and workload-level resource requests/limits where Kubernetes workloads are deployed. Apply policy thresholds that reflect the environment and service rather than assuming one number fits every workload.

A guardrail must reject missing or invalid environment context. Promotion between environments should be an explicit reviewed action, not an implicit side effect of changing a default.

## Alternatives considered

- **Use one shared environment configuration:** rejected because accidental cross-environment changes become harder to detect.
- **Rely only on naming conventions:** rejected because names do not enforce access boundaries.
- **Copy identical quotas everywhere:** rejected because capacity and service criticality differ.

## Consequences and trade-offs

Clear separation reduces accidental cross-environment impact but requires management of environment-specific state, roles and configuration. Resource limits improve predictability but must be tuned with observed workload behaviour to avoid throttling healthy services.

## Repository evidence and boundary

Terraform environment directories exist under `infra/environments/dev`, `staging` and `prod`; Kubernetes and Helm resources include workload configuration. The Go platform guardrail validates environment names and production-specific replica/DR conditions. Repository files do not prove that cloud accounts, Terraform state backends or live namespaces are isolated in operation.

## Verification

Review environment-specific provider/state configuration and role permissions. Test that invalid environment values are rejected and production rules are applied. For Kubernetes, validate actual requests/limits and namespace policies against the target cluster.

## Revisit when

The platform introduces shared cluster tenancy, quotas or separate cloud accounts. Record the actual isolation mechanism and test cross-environment access denial.