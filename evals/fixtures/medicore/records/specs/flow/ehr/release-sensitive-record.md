title: Release a sensitive record entry to the patient
description: On the patient's request, the him-officer releases a mental health, HIV or genetic entry to the portal.
components: hospital-backend portal staff-web
initiated-by: him-officer
---
## Purpose

Sensitive categories are hidden from the portal by default; the patient can still have them, through the @actor:him-officer.

## Main flow

1. The @actor:him-officer records the patient's request and chooses the entries to release.
2. Each released entry becomes visible in the portal; the release is audited with request, officer and time.

## Errors facing the actor

- No request recorded: "Record the patient's request first". Nothing is released.

## Scenarios

### Scenario: released

- **GIVEN** a patient request for their psychiatry notes
- **WHEN** the @actor:him-officer releases two notes
- **THEN** both notes appear in the portal and the release is audited

### Scenario: no request

- **GIVEN** a hidden HIV note
- **WHEN** the @actor:him-officer tries to release it without recording a request
- **THEN** the message "Record the patient's request first" is shown
