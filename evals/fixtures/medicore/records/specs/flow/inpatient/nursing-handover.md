title: Nursing handover
description: At shift change the outgoing nurse writes an SBAR handover per patient and the incoming nurse acknowledges each one; unacknowledged after 60 minutes flags to the ward's head nurse.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse
---
## Purpose

Information lost at shift change harms patients. The handover is structured and explicitly received.

## Main flow

1. The outgoing @actor:nurse writes an SBAR handover (situation, background, assessment, recommendation) for each of their patients.
2. The incoming @actor:nurse reads and acknowledges each patient's handover.
3. Each acknowledgement is recorded with who and when.

## Edge cases

- A handover not acknowledged 60 minutes after it was written is flagged to the ward's head nurse.

## Errors facing the actor

- An SBAR section left empty: "Complete <section>". Nothing is saved.

## Scenarios

### Scenario: handover acknowledged

- **GIVEN** an SBAR handover written for a patient
- **WHEN** the incoming @actor:nurse acknowledges it
- **THEN** the acknowledgement is recorded with who and when

### Scenario: not acknowledged

- **GIVEN** a handover written 60 minutes ago and not acknowledged
- **WHEN** the time passes
- **THEN** it is flagged to the ward's head nurse

### Scenario: incomplete SBAR

- **GIVEN** a handover without recommendation
- **WHEN** the outgoing @actor:nurse saves it
- **THEN** the message "Complete recommendation" is shown
