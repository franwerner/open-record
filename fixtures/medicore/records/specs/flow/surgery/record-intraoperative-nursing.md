title: Record intraoperative nursing
description: The circulating nurse records case times, staff and roles, positioning, counts, implants scanned by GS1/UDI into the patient's implant register, and specimens sent to pathology.
components: hospital-backend staff-web
initiated-by: nurse
---
## Purpose

The circulating @actor:nurse keeps the factual record of what happened in the room.

## Main flow

1. The @actor:nurse records times: in room, induction, incision, closure, out of room.
2. They record the staff present with their role on the case (surgeon, assistant, anesthesiologist, scrub nurse, circulating nurse), and patient positioning.
3. They record counts of sponges, needles and instruments at start, cavity closure and skin closure.
4. They scan each implant's GS1 or HIBCC UDI; it is added to the patient's implant register with lot, expiry and serial, and `implant-used` is published for supplies.
5. They label specimens and send them to pathology as orders.
6. For a case without PACU (local anesthesia by the surgeon alone), leaving the room completes the case and `case-completed` is published with the procedures performed and the room times.

## Errors facing the actor

- Incision before time-out complete: "Complete the time-out first". It is not recorded.
- Implant not readable: "Enter the UDI manually". It is not added until the UDI is entered.

## Scenarios

### Scenario: implant registered

- **GIVEN** a knee prosthesis with a GS1 UDI
- **WHEN** the @actor:nurse scans it
- **THEN** it is in the patient's implant register with lot and serial

### Scenario: specimen sent

- **GIVEN** a gallbladder removed
- **WHEN** the @actor:nurse labels it and sends it
- **THEN** a pathology order exists for it

### Scenario: incision blocked

- **GIVEN** time-out not complete
- **WHEN** the @actor:nurse records incision
- **THEN** the message "Complete the time-out first" is shown
