# ADR-021: Data Protection and Secret Handling

- **Status:** Proposed

## Context
Sensitive information can escape through more than the primary database. Backups, exports, CI logs, application diagnostics and configuration files can all contain valuable data or credentials. Protecting only one storage layer leaves avoidable exposure paths.

## Decision
Classify data before choosing storage and access controls. Use encrypted transport and encryption at rest for supported persistent stores and backups. Keep credentials in an approved secret manager or protected CI secret store; never commit them to source or print them in diagnostics. Restrict access by workload identity, rotate credentials when exposure is suspected and retain only information required for the operational purpose.

## Alternatives
Embedding secrets in configuration is convenient but exposes them to repository history and readers. Encrypting only primary storage ignores copies and backups. Logging complete payloads can help debugging but creates a separate disclosure risk.

## Consequences
Data owners need clear classification, retention, key ownership and recovery procedures. Encryption is only useful when key access and rotation are also managed.

## Evidence and limits
Repository policy checks provide related guardrails, but this ADR does not claim every deployed store, backup or log sink is already encrypted or connected to a live secret manager.

## Review triggers
Review when data classes, storage providers, secret managers or retention requirements change.