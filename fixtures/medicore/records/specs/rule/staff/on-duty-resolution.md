title: Who is on duty
description: The person on duty for a role, site and service is whoever holds the current shift, then the on-call person; alerts to on-call staff must be acknowledged within 10 minutes or escalate to the chief of service, then the medical director.
components: hospital-backend
---
## Purpose

Many specs say "the X on duty". This rule says who that is at any moment, and what happens when nobody answers.

## Rule

- The person on duty for a role at a site and service is, in order:
  1. the staff member on the current rota shift for that role (after swaps and absences);
  2. the on-call person for that role (on-site or de llamado).
- It is resolved when the alert is routed. If staff cannot answer within 2 seconds, the alert goes to the unit's fallback phone (the ward or service team phone) and the failure is logged.
- Clinical alerts to the person on duty that have no escalation of their own are acknowledged within 10 minutes; otherwise they escalate to the chief of service (a role), and 10 minutes later to the medical director (a role). An alert with its own escalation in its domain (critical results, pharmacy verification, ED observation and others) follows that escalation instead.
- If no one holds the role at all, the alert goes straight to the chief of service.
- De llamado staff answer the phone within 10 minutes and are on site within 60 minutes.

## Scenarios

### Scenario: shift holder

- **GIVEN** a @actor:pharmacist on the current Hospital A pharmacy shift
- **WHEN** "the pharmacist on duty at Hospital A" is asked
- **THEN** that @actor:pharmacist is returned

### Scenario: on-call

- **GIVEN** no anesthesiologist on site at night and one de llamado
- **WHEN** "the anesthesiologist on duty" is asked
- **THEN** the de llamado @actor:anesthesiologist is returned

### Scenario: escalation

- **GIVEN** an alert to the on-call surgeon not acknowledged after 10 minutes
- **WHEN** the time passes
- **THEN** it goes to the chief of service

### Scenario: nobody

- **GIVEN** no one rostered or on call for a role
- **WHEN** an alert is sent to that role
- **THEN** it goes to the chief of service
