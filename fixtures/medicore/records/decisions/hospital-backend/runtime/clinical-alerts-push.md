title: Clinical alerts: in-app plus push to hospital phones through nurse-mobile
description: Clinical alerts reach people in the app and as push notifications on hospital-issued phones through nurse-mobile; no paging system.
serves: specs/rule/inpatient/news2-escalation.md specs/quality/inpatient/alert-timeliness.md
---
## Context

NEWS2 escalations, rapid-response calls and other clinical alerts must reach a person wherever they are in the hospital.

## Decision

Alerts are shown in the app and delivered as push notifications to hospital-issued phones running nurse-mobile, including the @actor:rapid-response-team phone.

## Alternatives

- **A paging system.** Rejected: the hospitals are retiring their pagers.

## Consequences

- Every clinician who receives alerts needs a hospital-issued phone with nurse-mobile.
- Push delivery has to be monitored; the alert timeliness targets depend on it.
