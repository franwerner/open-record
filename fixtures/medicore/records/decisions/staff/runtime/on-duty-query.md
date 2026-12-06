title: On duty resolved by synchronous query at routing time
description: Modules ask staff's published interface who is on duty when routing an alert; after 2 s without answer the alert goes to the unit's fallback phone and the failure is logged; on-duty-changed is only for displays.
serves: specs/rule/staff/on-duty-resolution.md specs/quality/staff/on-duty-lookup.md
---
## Context

Alerts must reach the person on duty now, not the one cached minutes ago.

## Decision

- Modules resolve the person on duty by a synchronous query to staff's published interface at the moment they route an alert.
- If staff does not answer within 2 seconds, the alert goes to the unit's fallback phone (the ward or service team phone) and the failure is logged.
- `on-duty-changed` events are used only by boards and screens that display who is on duty.

## Alternatives

- **Each module caching on-duty data from events.** Not chosen.

## Consequences

- Every unit needs a fallback phone configured.
- Verification: a test that a slow staff answer routes to the fallback phone.
