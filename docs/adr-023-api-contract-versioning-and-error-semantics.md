# ADR-023: API Contract Versioning and Error Semantics

- **Status:** Proposed

## Context
API clients do not necessarily upgrade at the same time as servers. Removing a field, changing its meaning or returning inconsistent errors can break consumers during otherwise routine deployments.

## Decision
Publish an explicit request and response contract for externally consumed APIs. Prefer additive compatible changes. Version breaking changes and provide a documented migration window. Return stable machine-readable error identifiers with safe human-readable messages; do not expose stack traces, credentials or internal implementation details. Validate requests at the boundary and test compatibility against supported client versions.

## Alternatives
Unannounced breaking changes are simple for the server team but force coordinated client releases. Supporting every historical version forever is expensive, so each API needs a stated support window. Free-form error strings are not a reliable client contract.

## Consequences
API owners must maintain schemas, compatibility tests and deprecation communication. Clients can handle known error classes without parsing unstable text.

## Evidence and limits
The repository contains API and application areas, but this ADR does not assert every endpoint already follows a versioned public contract. Adoption must be verified per service.

## Review triggers
Review when exposing an API, changing a request/response schema or ending support for a version.