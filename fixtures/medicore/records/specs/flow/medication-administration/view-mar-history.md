title: View a patient's MAR history
description: Physicians, residents and pharmacists see on staff-web every dose of a patient: given, held, refused, missed, overrides, infusions and intraoperative drugs.
components: medication-administration staff-web
initiated-by: physician resident-physician pharmacist
---
## Purpose

Prescribers and pharmacists need to see what was actually given, not only what was ordered. Used by the @actor:physician, @actor:resident-physician and @actor:pharmacist.

## Main flow

1. The user opens a patient's MAR history, by day or by order.
2. Every scheduled and PRN dose is shown with its state, real and documented times, who gave it, double checks, overrides, reasons, PRN effects, infusion events, and intraoperative drugs from the anesthesia record.

## Scenarios

### Scenario: history by order

- **GIVEN** an antibiotic order with 6 doses, one held
- **WHEN** a @actor:pharmacist opens the history by order
- **THEN** 5 given and 1 held with its reason are shown

### Scenario: intraoperative drugs

- **GIVEN** a patient operated on today
- **WHEN** a @actor:physician opens today's MAR history
- **THEN** the drugs from the anesthesia record are shown
