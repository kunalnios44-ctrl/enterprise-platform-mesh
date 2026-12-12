# ADR-019: Assign Identity Permissions by Task, Scope and Environment

- **Status:** Accepted
- **Decision area:** IAM, Kubernetes RBAC and service identity

## Context

Platform repositories commonly contain jobs that only read configuration, jobs that build artifacts, and jobs that deploy or administer infrastructure. Giving all of them the same broad role makes a compromise in the least privileged task equivalent to a compromise of the entire platform. Shared identities also make audit records less useful.

## Decision

Create distinct identities or roles for distinct responsibilities. Grant only the minimum verbs, resources and scopes required. Separate read/verification permissions from write/deployment permissions and administrative access. Scope permissions to the intended repository, environment, namespace or cloud resource where the platform supports it. Avoid wildcard permissions unless the exact need is documented and reviewed.

Kubernetes service accounts should not receive cluster-wide permissions by default. Cloud roles and GitHub workflow permissions should be similarly narrow. Access should have an owner and a review/revocation path. Temporary elevation must be time-bounded and auditable.

## Alternatives considered

- **One platform-admin role for all automation:** rejected because it creates unnecessary blast radius.
- **Namespace isolation as the only control:** rejected because identities may still hold broader cluster or cloud permissions.
- **Copy/paste role policies without ownership:** rejected because stale permissions accumulate.

## Consequences and trade-offs

Least privilege improves containment and attribution but increases the number of role definitions and the care needed when workflows change. Permissions should be expanded only in response to a demonstrated need, not pre-emptively.

## Repository evidence and boundary

The repository contains Kubernetes service-account/RBAC-related YAML and OIDC/RBAC policy configuration under `security/` and `deploy/k8s-guardrail.yaml`. The security policy evaluator checks a supplied least-privilege evidence flag. These are configuration and policy artifacts; they do not prove that a live cloud IAM or Kubernetes RBAC policy has been applied and tested.

## Verification

Review workflow-level `permissions`, cloud role trust and policy documents, Kubernetes Role/ClusterRole bindings and service-account usage. Test both allowed actions and denied actions using the actual identity. Confirm that read-only checks cannot mutate resources.

## Revisit when

New controllers, operators, deployment jobs or cloud integrations are added. Re-evaluate permissions from observed API calls and remove privileges no longer needed.