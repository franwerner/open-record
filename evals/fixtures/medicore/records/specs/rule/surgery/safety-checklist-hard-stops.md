title: Safety checklist hard stops
description: The WHO checklist is enforced: sign-in before induction, time-out before incision (a hard stop on recording incision), sign-out before the patient leaves the room.
components: hospital-backend
---
## Purpose

The WHO surgical safety checklist only works if it cannot be skipped.

## Rule

- Sign-in is completed before induction of anesthesia.
- Time-out is completed before incision; incision cannot be recorded until it is.
- Sign-out is completed before the patient leaves the room; the counts must be reconciled before sign-out.
- Each phase records who confirmed each item and when.

## Scenarios

### Scenario: incision blocked

- **GIVEN** a case with sign-in done and time-out not done
- **WHEN** the circulating @actor:nurse tries to record incision
- **THEN** it is refused until the time-out is complete

### Scenario: leaving blocked

- **GIVEN** a case with sign-out not done
- **WHEN** the patient's exit from the room is recorded
- **THEN** it is refused until sign-out is complete

### Scenario: complete

- **GIVEN** time-out complete
- **WHEN** incision is recorded
- **THEN** it is accepted
