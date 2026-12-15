title: EHR owns vitals and NEWS2; inpatient escalates
description: The ehr module stores vital signs and computes NEWS2, publishing vitals-recorded with the score; inpatient only flags and escalates.
serves: specs/flow/inpatient/record-vital-signs.md specs/rule/inpatient/news2-escalation.md
depends-on: decisions/hospital-backend/structure/modulith-events-and-kafka.md
---
## Context

Vital signs are part of the clinical record and are taken in the ED, on wards and in clinics. NEWS2 escalation is a ward workflow.

## Decision

- ehr stores vital signs and computes NEWS2 on each entry, then publishes `vitals-recorded` with the values and the score.
- inpatient listens, raises the physician and rapid-response alerts, and tracks when vitals are due.

## Alternatives

- **Inpatient owns ward vitals.** Rejected: vitals would be split by where they were taken.

## Consequences

- One place to read a patient's vitals history.
- Verification: import rules so inpatient does not write vitals, plus review.
