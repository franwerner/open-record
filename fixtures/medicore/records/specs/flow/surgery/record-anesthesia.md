title: Record the anesthesia
description: The anesthesiologist records induction, airway, drugs, fluids, events and vitals entered by hand every 5 minutes on a tablet; each drug is published to MAR.
components: surgery medication-administration staff-web
initiated-by: anesthesiologist
---
## Purpose

The anesthesia record is the @actor:anesthesiologist's account of the case. Monitor integration is a later phase.

## Main flow

1. The @actor:anesthesiologist records induction time and technique, airway management, and the anesthesia type.
2. During the case they record vitals every 5 minutes on a tablet quick-entry screen, drugs with dose, route and time, fluids and blood loss, and events.
3. Each drug is published as `intraoperative-drug-recorded` so it appears on the MAR timeline.
4. At the end they record emergence and handover to PACU.

## Branches

- **[2] a blood transfusion**: recorded in MAR with the unit scanned (ISBT 128) and the two-person bedside check.
- **[2] a drug corrected**: the correction is published and replaces the MAR entry.

## Errors facing the actor

- Vitals not entered for more than 5 minutes: the quick-entry screen shows "Vitals due". Nothing is blocked.

## Scenarios

### Scenario: drug recorded

- **GIVEN** a case in progress
- **WHEN** the @actor:anesthesiologist records fentanyl 100 mcg IV at 09:30
- **THEN** it is in the anesthesia record and `intraoperative-drug-recorded` is published

### Scenario: vitals due

- **GIVEN** last vitals entered 6 minutes ago
- **WHEN** the quick-entry screen is open
- **THEN** it shows "Vitals due"
