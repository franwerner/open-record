title: Surgical case lifecycle
description: A case is requested, scheduled, ready, in the room, in surgery, closing, in PACU and completed; it can be postponed or cancelled before incision.
components: hospital-backend
---
## Purpose

Defines where a surgical case is, from request to recovery.

## States and transitions

- new → requested (request-surgery)
- requested → scheduled (schedule-surgical-case or add-emergency-case)
- scheduled → ready (case-readiness is met)
- ready → scheduled (readiness is lost, for example the assessment is invalidated)
- ready → in-room (the patient enters the OR after sign-in)
- scheduled → in-room (an emergency case entering under exemption)
- in-room → in-surgery (incision recorded after time-out)
- in-room → cancelled (the procedure is abandoned before incision, with a reason)
- in-surgery → closing (closure started)
- closing → in-pacu (sign-out complete and the patient leaves the room for PACU)
- closing → completed (sign-out complete and the patient leaves without PACU, for local anesthesia by the surgeon alone)
- in-pacu → completed (discharge from PACU)
- requested → cancelled (cancel-or-postpone-case)
- scheduled → cancelled (cancel-or-postpone-case)
- ready → cancelled (cancel-or-postpone-case)
- scheduled → postponed (cancel-or-postpone-case)
- ready → postponed (cancel-or-postpone-case)
- postponed → scheduled (schedule-surgical-case gives a new date)

## Scenarios

### Scenario: full path

- **GIVEN** a requested elective case
- **WHEN** it is scheduled, becomes ready, enters, is operated, closed, recovered and discharged from PACU
- **THEN** it passes each state to completed

### Scenario: no incision before in-room

- **GIVEN** a ready case not in the room
- **WHEN** incision is recorded
- **THEN** it stays ready

### Scenario: no cancellation after incision

- **GIVEN** a case in surgery
- **WHEN** someone tries to cancel it
- **THEN** it stays in surgery
