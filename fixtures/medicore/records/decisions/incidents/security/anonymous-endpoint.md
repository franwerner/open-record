title: Anonymous reports through an endpoint that records no identity
description: Anonymous reports use a dedicated endpoint whose logs and audit trail record no user, session, device or IP; the session only proves the caller is staff; access-control carves this endpoint out of auditing.
serves: specs/rule/incidents/anonymous-reporting.md
---
## Context

Anonymity must survive logs and audit trails, not only the incident table.

## Decision

- Anonymous reports are submitted to a dedicated endpoint.
- Its request logging and audit trail record no user, session, device or IP address.
- The caller's session is used only to check that they are staff, and is not stored with the report.
- Access-control explicitly carves this endpoint out of the "every action is audited" rule.

## Alternatives

- **Storing the identity hidden.** Rejected: anonymity means the identity is not stored at all.

## Consequences

- An abusive anonymous report cannot be traced; that risk is accepted.
- Verification: a test that no identifying field appears in any log or audit row for an anonymous report.
