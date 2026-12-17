title: Review an incident
description: The patient safety officer confirms type and WHO severity, marks sentinel events, records findings and moves the incident under review.
components: hospital-backend staff-web
initiated-by: patient-safety-officer
---
## Purpose

Review turns a report into an understood event. Done by the @actor:patient-safety-officer within 7 days.

## Main flow

1. The @actor:patient-safety-officer opens a reported incident.
2. They confirm or change the type and set the final WHO severity; they mark it sentinel when it is on the sentinel list.
3. They record investigation findings and, optionally, feedback for the reporter.
4. The incident is under review; the head of the unit involved can now read it.

## Branches

- **[2] severity set to severe or death**: the medical director alert starts if not already sent.

## Scenarios

### Scenario: reviewed

- **GIVEN** a reported medication error
- **WHEN** the @actor:patient-safety-officer sets severity moderate and records findings
- **THEN** it is under review and the unit head can read it

### Scenario: sentinel

- **GIVEN** a reported retained sponge
- **WHEN** it is marked sentinel
- **THEN** a root-cause analysis is due in 45 days
