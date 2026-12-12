# ADR-011: Limit Exposure During Rollouts and Expand Only on Evidence

- **Status:** Accepted
- **Decision area:** Progressive delivery and rollout policy

## Context

A defect introduced by a release can affect every instance if traffic is shifted all at once. Progressive delivery reduces initial exposure, but a canary is not inherently safe: an excessive traffic percentage, too few replicas or a rollout in an unsuitable namespace can still create avoidable risk.

## Decision

Represent rollout intent explicitly and validate it before execution. Require named application, cluster, namespace and strategy fields; use a positive replica count; and bound canary percentage to the supported range. The current rollout guardrail applies a conservative rule that a canary strategy must not exceed 50 percent and requires at least two replicas. It also rejects the Kubernetes `default` namespace for this production-style check.

Traffic expansion should depend on relevant health evidence and an operator/controller decision. This ADR does not define a universal canary duration or claim that the repository currently shifts live traffic.

## Alternatives considered

- **Big-bang rollout:** rejected as the default for changes with meaningful production risk.
- **Allow any canary percentage:** rejected because a nominal canary can expose most users.
- **Automatically infer rollout safety from replica count:** rejected because replicas alone do not establish capacity or health.

## Consequences and trade-offs

Explicit limits make invalid rollout requests easier to catch, but the 50 percent cap and two-replica floor are baseline policy values, not universally optimal settings. Real services may need stricter thresholds based on capacity, topology and failure domains.

## Repository evidence and boundary

`platform/rollout_guardrail.py` validates the JSON rollout specification and evaluates namespace, canary percentage and replica count. GitOps and Helm configuration is stored under `platform/`. The Python check does not itself control traffic or observe a live rollout.

## Verification

Test percentages 0, 50, 51 and 100; replica counts 0, 1 and 2; missing fields; and namespace case/whitespace handling. A live implementation must additionally test health-based pause, abort and promotion behaviour.

## Revisit when

A rollout controller is integrated or service-specific policies are introduced. Move thresholds into reviewed configuration with ownership and tests rather than silently changing the baseline.