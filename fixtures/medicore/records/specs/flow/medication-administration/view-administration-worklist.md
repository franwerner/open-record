title: View the administration worklist
description: A nurse sees, for their patients, doses due, overdue and upcoming, PRN medications and reassessments due, on nurse-mobile or staff-web.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

The @actor:nurse needs one list of what to give now, next, and what is late.

## Main flow

1. The @actor:nurse opens their worklist for the patients assigned to them.
2. For each patient: overdue doses first, then due, then upcoming in the next 4 hours; PRN medications available with time of last dose; PRN reassessments due. High-alert and time-critical doses are marked.
3. The list updates by itself as orders change.

## Scenarios

### Scenario: worklist content

- **GIVEN** a patient with an overdue antibiotic, a due insulin and a PRN analgesic
- **WHEN** the @actor:nurse opens the worklist
- **THEN** the antibiotic shows overdue and time-critical, insulin shows due and high-alert, and the PRN shows its last dose

### Scenario: order change

- **GIVEN** the worklist open
- **WHEN** an order is discontinued
- **THEN** its doses disappear without a reload
