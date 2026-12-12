# ADR-014: Use Evidence-Led Incident Triage and Blameless Learning

- **Status:** Accepted
- **Decision area:** Incident response and continuous improvement

## Context

Incidents often cross code, infrastructure, identity and operational boundaries. Under pressure, teams may jump to a plausible explanation, change several things at once or focus on individual actions rather than the conditions that made failure possible. That makes recovery harder and allows the same failure mode to return.

## Decision

Triage from observable evidence. Establish impact, affected component, start time, recent changes and current safety constraints before making a high-impact change. Preserve relevant sanitized logs, workflow run identifiers, commit SHAs, alerts and configuration revisions. Separate containment and service restoration from later root-cause analysis.

Postmortems should be blameless and specific. Describe the timeline, contributing conditions, detection gaps and decisions made. Actions must have an owner, a verifiable outcome and a priority. Where a guardrail or test would prevent recurrence, add it through normal review rather than making an unreviewed production change during the incident.

## Alternatives considered

- **Assign individual blame:** rejected because it obscures system and process contributors.
- **Change multiple variables at once:** rejected because it makes causal analysis difficult.
- **Close an incident with “monitoring improved”:** rejected unless the new signal and its validation are stated.

## Consequences and trade-offs

Evidence-led response improves learning and makes follow-up measurable. It requires disciplined record keeping and time for review. Not every event needs a full postmortem; severity and learning value should determine depth, but recurring or high-impact incidents must not disappear into informal chat.

## Repository evidence and boundary

The repository contains operational runbooks and domain-specific diagnostics, plus GitHub Actions verification workflows. These provide material for investigation but do not constitute a staffed on-call process, incident-management platform or completed postmortem program.

## Verification

A postmortem action is complete only when its code, test, alert or documented procedure is present and verified. Review recurring CI failures for systemic causes such as trigger overlap, skipped checks or unowned security findings.

## Revisit when

A formal incident process or service ownership model is adopted. Add severity definitions, escalation paths, communication roles and retention rules based on the actual operating model.