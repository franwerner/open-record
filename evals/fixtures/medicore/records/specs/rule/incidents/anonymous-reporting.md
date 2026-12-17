title: Anonymous reporting
description: An anonymous report stores no reporter identity, device or IP address; it gets no follow-up or feedback.
components: hospital-backend
---
## Purpose

Staff report more when they cannot be identified. Anonymity must be real, not just hidden.

## Rule

- When a report is made anonymously, MediCore stores no reporter identity, no device identifier and no IP address for that report, in the incident or in any log.
- An anonymous reporter gets no follow-up and no feedback; the report does not appear in anyone's "my reports".
- A non-anonymous report stores the reporter, who can follow it.

## Scenarios

### Scenario: anonymous

- **GIVEN** a @actor:nurse reporting a fall anonymously
- **WHEN** the report is saved
- **THEN** no reporter, device or IP is stored with it or logged for it

### Scenario: no follow-up

- **GIVEN** an anonymous report
- **WHEN** the @actor:nurse opens their reports
- **THEN** it is not listed

### Scenario: named report

- **GIVEN** a @actor:pharmacist reporting with their name
- **WHEN** they open their reports
- **THEN** it is listed with its status
