title: Open automatic incidents
description: A signed surgical count exception and a wrong-patient dose recorded after the fact each open an incident automatically, filled in and linked.
components: hospital-backend
initiated-by: clock
---
## Purpose

Some events are incidents by definition; they are opened without waiting for someone to report. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`count-exception-signed` published by surgery, or `wrong-patient-dose-recorded` published by medication administration.

## Main flow

1. An incident is opened at the hospital where it happened: type count exception or wrong-patient event, time, patient, linked to the case or dose, with no reporter.
2. It appears for the @actor:patient-safety-officer as any reported incident.

## Edge cases

- The same event twice opens one incident.

## Scenarios

### Scenario: count exception

- **GIVEN** a count exception signed in OR 2 at Hospital A
- **WHEN** the event arrives
- **THEN** a count exception incident linked to the case is reported at Hospital A

### Scenario: wrong-patient dose

- **GIVEN** a wrong-patient dose recorded on ward 3B
- **WHEN** the event arrives
- **THEN** a wrong-patient event incident linked to both records is reported
