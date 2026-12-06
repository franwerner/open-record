title: NEWS2 escalation
description: NEWS2 is computed on every vitals entry; a total of 5 or more, or any single parameter scoring 3, alerts the responsible physician; 7 or more triggers a rapid-response alert.
components: inpatient emergency ehr nurse-mobile
---
## Purpose

Deterioration shows in vital signs before it is obvious at the bedside. NEWS2 turns vital signs into an escalation that does not depend on someone noticing.

## Rule

- NEWS2 is computed on every vital-signs entry, wherever it is recorded (ED, wards, clinics).
- It escalates only for inpatients and for ED patients in observation:
  - Total 5 or more, or any single parameter scoring 3: the responsible @actor:physician is alerted.
  - Total 7 or more: the @actor:rapid-response-team is alerted on their team phone, in addition to the physician alert.

## Scenarios

### Scenario: total 5

- **GIVEN** an inpatient
- **WHEN** a @actor:nurse records vital signs giving NEWS2 5
- **THEN** the responsible @actor:physician is alerted and no rapid-response alert is raised

### Scenario: single parameter 3

- **GIVEN** an inpatient
- **WHEN** vital signs give a total of 3 with respiratory rate scoring 3
- **THEN** the responsible @actor:physician is alerted

### Scenario: total 7

- **GIVEN** an inpatient
- **WHEN** vital signs give NEWS2 7
- **THEN** a rapid-response alert is raised and the responsible @actor:physician is alerted

### Scenario: total 4 no single 3

- **GIVEN** an inpatient
- **WHEN** vital signs give NEWS2 4 with no parameter scoring 3
- **THEN** no alert is raised
