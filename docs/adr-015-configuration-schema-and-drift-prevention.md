# ADR-015: Validate Configuration Strictly and Make Defaults Visible

- **Status:** Accepted
- **Decision area:** Configuration contracts and drift

## Context

Configuration is executable behaviour. A missing field, unexpected type or silently accepted unknown key can change a deployment or policy decision without a clear review signal. Implicit defaults are particularly risky when different environments interpret the same file differently.

## Decision

Define required configuration fields and accepted types explicitly. Validate before evaluating policy or starting an operation. Reject unknown fields where strict decoding is supported and reject missing/null required values rather than guessing. Numeric fields must have documented ranges; string values must be normalized only where that normalization is part of the contract.

Defaults must be visible in code or configuration documentation and must be safe for the component's context. Do not use a permissive fallback to convert invalid production configuration into a successful check. Keep examples and tests aligned with the schema.

## Alternatives considered

- **Ignore unknown fields:** rejected for security-sensitive configuration because misspellings can be silently ignored.
- **Fill every missing field with a default:** rejected because absence may indicate an incomplete or unsafe configuration.
- **Validate only in production:** rejected because errors should be caught during development and CI.

## Consequences and trade-offs

Strict schemas make changes safer and diagnostics clearer, but require deliberate schema evolution. New fields may require coordinated updates to code, fixtures and documentation. A strict parser does not prevent runtime drift between declared and deployed state; that requires an external comparison.

## Repository evidence and boundary

`platform-guardrail/main.go` uses strict JSON decoding, rejects unknown fields and requires non-null fields. Python guardrails validate required keys and types in their own payloads. Terraform and Kubernetes configuration are versioned in the repository. These checks do not continuously compare live environments with Git.

## Verification

Test missing, null, unknown, wrongly typed and out-of-range values. Validate representative configuration files in CI. When schema changes, update examples and compatibility notes in the same change.

## Revisit when

A versioned shared schema or generated validation layer is introduced. Define migration and deprecation periods before changing consumers.