title: Cancel appointments on a patient's death
description: When patient-deceased is published, all future appointments and waitlist entries of the patient are cancelled or removed, without messages to the patient.
components: hospital-backend
initiated-by: clock
---
## Purpose

No reminders, offers or appointments must continue for someone who has died. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`patient-deceased` published by patient-registry.

## Main flow

1. Every future appointment of the patient is cancelled with reason "patient deceased", and its slot released.
2. Every waiting or offered waitlist entry is removed.
3. No message is sent to the patient or their caregivers about these cancellations.

## Edge cases

- The same event delivered twice changes nothing the second time.
- If the death is later reversed, appointments are not restored automatically.

## Scenarios

### Scenario: appointments cancelled

- **GIVEN** a patient with 2 future appointments and a waiting waitlist entry
- **WHEN** `patient-deceased` is published
- **THEN** both appointments are cancelled with reason "patient deceased", the slots are released and the entry is removed

### Scenario: no messages

- **GIVEN** a patient with a future appointment
- **WHEN** `patient-deceased` is published
- **THEN** no cancellation message is sent

### Scenario: duplicate event

- **GIVEN** a `patient-deceased` event already processed
- **WHEN** it is delivered again
- **THEN** nothing changes
