title: Waitlist entry lifecycle
description: A waitlist entry waits, is offered freed slots, and ends booked, expired or removed.
components: hospital-backend
---
## Purpose

Defines the states of a patient's place on a waitlist.

## States and transitions

- new → waiting (add-to-waitlist)
- waiting → offered (offer-freed-slot-to-waitlist offers it a matching slot)
- offered → booked (the offer is accepted)
- offered → waiting (the offer is declined or its 2-hour window expires)
- waiting → expired (the latest acceptable date passes)
- waiting → removed (a @actor:receptionist removes it, or the patient dies)
- offered → removed (the patient dies)

## Scenarios

### Scenario: declined offer returns to waiting

- **GIVEN** an offered entry
- **WHEN** the @actor:patient declines
- **THEN** the entry is waiting again

### Scenario: offer times out

- **GIVEN** an entry offered a slot 2 hours ago with no answer
- **WHEN** the window expires
- **THEN** the entry is waiting again

### Scenario: entry expires

- **GIVEN** a waiting entry whose latest acceptable date was yesterday
- **WHEN** the date passes
- **THEN** the entry is expired

### Scenario: booked entry cannot be offered again

- **GIVEN** a booked entry
- **WHEN** another slot is freed
- **THEN** it is not offered to this entry
