# ADR-016: Evolve Interfaces Through Explicit, Backward-Aware Changes

- **Status:** Accepted
- **Decision area:** API, configuration and data contract evolution

## Context

A repository can contain independently deployed scripts, services and workflows. A change to a JSON field, command-line result or database shape may reach components at different times. A breaking change deployed in one step can leave an older consumer unable to operate or make rollback impossible.

## Decision

Prefer additive changes where they can be introduced safely: add a field as optional, deploy consumers that understand it, then make it required only after all callers have migrated. When a breaking change is unavoidable, identify all consumers, document the migration sequence and define the rollback boundary before merging.

Reject ambiguous or incompatible input explicitly. Do not silently reinterpret an old field or change the meaning of an existing exit code. Database migrations, when introduced, should use an expand/migrate/contract approach where appropriate and preserve a tested recovery path.

## Alternatives considered

- **Change producer and consumer simultaneously without compatibility:** rejected because independently deployed components may not update together.
- **Keep every old contract forever:** rejected because it prevents safe cleanup and creates permanent complexity.
- **Silently coerce old data:** rejected because hidden transformations are difficult to audit.

## Consequences and trade-offs

Compatibility reduces deployment coordination risk but may temporarily require support for two schema versions. The team must define when old formats are removed. “Zero downtime” is an objective, not a guarantee made by this ADR; it depends on runtime topology, migration mechanics and operational testing.

## Repository evidence and boundary

The repository has JSON contracts across its guardrails and a SQLite-backed Payment Core prototype. Tests exist alongside these components. This ADR does not claim that a production database migration framework or zero-downtime deployment process is currently implemented.

## Verification

Test old and new payload fixtures during a transition. For database changes, test migration from a representative prior schema, application compatibility during the transition and rollback limitations. Document any irreversible step.

## Revisit when

A shared API/schema versioning strategy or production database migration system is adopted. Record supported versions and deprecation dates in that decision.