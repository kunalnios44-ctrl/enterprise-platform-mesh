# ADR-007: Promote Releases Only on Explicit Evidence and Preserve a Rollback Path

- **Status:** Accepted
- **Decision area:** Release progression and recovery

## Context

A deployment can pass a build and still fail under real traffic. Promoting directly from development to production without reviewing rollout constraints, service health and recovery options increases the cost of discovering a defect. Rollback also becomes risky when the prior artifact or configuration cannot be identified.

## Decision

Treat promotion as a sequence of separately reviewed transitions. Before increasing exposure, require the checks applicable to the release: source/build tests, security evidence, valid rollout parameters, relevant service-health signals and recovery readiness. Keep the artifact and configuration identity for each transition. A failed gate halts progression; it does not trigger an undocumented attempt to repair or bypass the policy.

Rollback must refer to a known prior artifact/configuration and a documented operational procedure. A rollback plan is not proof that rollback has been tested. Any automatic rollback mechanism must define its trigger, timeout, ownership and safety conditions before activation.

## Alternatives considered

- **Promote on build success alone:** rejected because build correctness does not establish runtime health.
- **Always roll back automatically on any alert:** rejected because transient or unrelated signals can make automatic rollback harmful.
- **Rebuild the previous version during an incident:** rejected as the default because it may not reproduce the original artifact.

## Consequences and trade-offs

Promotion becomes more deliberate and auditable, but may take longer. Teams must define which signals are authoritative and how long they must remain healthy. The policy does not prescribe a single deployment controller or claim that a production rollout currently exists.

## Repository evidence and boundary

`platform/rollout_guardrail.py` validates rollout input, namespace, replica count and canary percentage. SLO and DR evaluators exist under `observability/` and `dr-backup/`. GitOps configuration is under `platform/gitops/`. These are separate checks/configuration; the repository does not demonstrate a fully connected production promotion-and-rollback controller.

## Verification

Test unsafe rollout specifications, invalid inputs and threshold boundaries. For a real release, retain the source commit, immutable artifact digest, deployment revision, gate results and rollback target in the release record.

## Revisit when

A live deployment controller or progressive delivery tool is integrated. Define promotion states and rollback automation from its actual API and observed failure modes.