# ADR-009: Prefer Federated, Short-Lived Credentials and Narrow Permissions

- **Status:** Accepted
- **Decision area:** Automation identity and credential lifecycle

## Context

A static credential stored in a repository secret can be copied, reused or remain valid long after the workflow that needed it has finished. Broad permissions increase the impact of accidental exposure. CI systems need a way to authenticate without distributing long-lived cloud keys to every job.

## Decision

Prefer OIDC-based workload identity federation when supported by the target provider and workflow. Scope trust conditions to the intended repository, branch or environment and workflow identity. Grant only the actions and resources required by the job. Separate read-only verification from deployment or administrative permissions. Do not print tokens or credentials in logs.

When federation is unavailable, any static credential must be narrowly scoped, stored in an approved secret store, rotated and given a documented owner and expiry. Missing required credentials must fail closed rather than silently downgrade to an unauthenticated path.

## Alternatives considered

- **One shared administrator key:** rejected because it creates a large, difficult-to-audit blast radius.
- **Commit credentials into configuration:** rejected outright because version control is not a secret store.
- **Assume OIDC is automatically secure:** rejected; trust conditions and permissions still require least-privilege design.

## Consequences and trade-offs

Federation reduces long-lived secret handling but requires correct identity-provider configuration and careful trust policies. Permission minimization can make workflows more explicit and occasionally requires additional role design. A workflow permission declaration is not proof that a cloud-side role is configured correctly.

## Repository evidence and boundary

The security policy evaluator accepts an `oidc_enabled` evidence field, and security YAML documents OIDC/RBAC guardrails. This is policy representation, not a live identity federation integration. Actual provider trust configuration and token exchange must be verified in the target account.

## Verification

Inspect workflow `permissions`, OIDC trust conditions and cloud role policies. Test that untrusted branches/environments cannot obtain deployment identity and that read-only jobs cannot mutate resources.

## Revisit when

A specific cloud provider or identity broker is connected. Record the issuer, audience, subject constraints, role mapping and rotation/incident procedure without publishing secrets.