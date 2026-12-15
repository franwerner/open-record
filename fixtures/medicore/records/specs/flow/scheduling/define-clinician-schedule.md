title: Define a clinician schedule
description: The scheduling coordinator sets a clinician's weekly template (site, room, days, hours, slot length, appointment types) and slots are generated from it.
components: hospital-backend staff-web
initiated-by: scheduling-coordinator
---
## Purpose

Every bookable slot comes from a clinician's weekly template. The @actor:scheduling-coordinator builds and changes it; clinicians only request changes.

## Main flow

1. The @actor:scheduling-coordinator picks a clinician and a specialty.
2. They define weekly blocks: site, room, weekday, start and end time, slot length, and the appointment types each block accepts.
3. The system checks schedulable-clinician and no-double-booking, saves the template and generates open slots up to 6 months ahead.

## Branches

- **[2] a block is changed while slots in it are booked**: the booked appointments stay; only open slots are regenerated. Appointments that no longer fit the new template are listed for rebooking.

## Errors facing the actor

- Clinician without an active credential for the specialty: "This clinician has no active credential for <specialty>". Nothing is saved.
- Overlapping block at another site: "Overlaps with <site> <day> <time>". Nothing is saved.

## Scenarios

### Scenario: template creates slots

- **GIVEN** a credentialed dermatologist
- **WHEN** the @actor:scheduling-coordinator defines Tuesdays 08:00-12:00 at Clinic B, 20-minute slots, follow-ups and first visits
- **THEN** 12 open slots are generated for every Tuesday in the next 6 months

### Scenario: change keeps booked appointments

- **GIVEN** a Tuesday block with one booked slot at 08:00
- **WHEN** the block is changed to start at 09:00
- **THEN** the 08:00 appointment stays and is listed for rebooking

### Scenario: uncredentialed refused

- **GIVEN** a clinician without a cardiology credential
- **WHEN** a cardiology block is defined for them
- **THEN** the message "This clinician has no active credential for cardiology" is shown and nothing is saved

### Scenario: overlap refused

- **GIVEN** a clinician at Hospital A on Mondays 08:00-12:00
- **WHEN** a block at Clinic B on Mondays 11:00-13:00 is defined
- **THEN** the message "Overlaps with Hospital A Monday 08:00-12:00" is shown and nothing is saved
