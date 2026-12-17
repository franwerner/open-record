title: Discharge an ambulatory surgery patient
description: From the step-down area (phase II), the nurse discharges the ambulatory patient home with an adult companion, and the next-day phone call is scheduled.
components: hospital-backend staff-web
initiated-by: nurse
---
## Purpose

Ambulatory patients go home the same day, but only safely and accompanied. Done by the @actor:nurse.

## Main flow

1. In the step-down area, the @actor:nurse confirms the discharge criteria and that an adult companion is present, recording the companion's name and phone.
2. They give the discharge instructions and record the discharge.
3. A follow-up phone call is scheduled for the next day.

## Errors facing the actor

- No adult companion recorded: "An adult companion is required". The patient is not discharged.

## Scenarios

### Scenario: discharged home

- **GIVEN** an ambulatory patient in step-down meeting criteria, with an adult companion
- **WHEN** the @actor:nurse discharges them
- **THEN** the discharge is recorded and tomorrow's call is scheduled

### Scenario: no companion

- **GIVEN** a patient with no companion
- **WHEN** the @actor:nurse tries to discharge
- **THEN** the message "An adult companion is required" is shown
