title: Receive study available
description: When the RIS/PACS reports a study available, the imaging order becomes performed and appears on the reporting worklist.
components: hospital-backend integration
initiated-by: pacs
---
## Purpose

@actor:pacs tells MediCore a study has been performed, so radiologists can report it.

## Trigger

A study-available message from @actor:pacs.

## Main flow

1. The message is matched to its imaging order.
2. The order becomes performed, with the image link, and appears on the reporting worklist ordered by priority. `study-performed` is published.

## Edge cases

- No matching order: the message is held for the @actor:radiology-technician to review, and is attached to no patient.
- The order is found but the patient demographics in the message disagree with the order's patient: the message goes to the @actor:him-officer queue, and is attached to no patient.
- The same message twice changes nothing the second time.

## Scenarios

### Scenario: study available

- **GIVEN** a placed CT order
- **WHEN** @actor:pacs reports its study available
- **THEN** the order is performed and on the reporting worklist

### Scenario: duplicate

- **GIVEN** a performed order
- **WHEN** the same message arrives again
- **THEN** nothing changes
