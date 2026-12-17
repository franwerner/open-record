title: Triage a patient
description: The triage nurse assigns ESI 1-5 with vital signs and an allergy check; ESI 1 and 2 go straight to the treatment area; in mass-casualty mode START is used instead.
components: hospital-backend staff-web
initiated-by: triage-nurse
---
## Purpose

Triage sets clinical priority for everything that follows. MediCore uses the 5-level ESI scale, and START while mass-casualty mode is on.

## Main flow

1. The @actor:triage-nurse opens an arrived visit and records vital signs and the chief complaint, and checks the patient's allergies.
2. They assign an ESI level from 1 to 5.
3. The visit becomes triaged and takes its place in the queue as ed-queue-order describes. ESI 3 to 5 patients go to the waiting room; ESI 1 and 2 never do.

## Branches

- **[2] ESI 1**: the patient goes straight to a resuscitation box and the @actor:ed-charge-nurse is alerted.
- **[2] mass-casualty mode is on**: the @actor:triage-nurse assigns a START category (red, yellow, green or black) instead of ESI.

## Errors facing the actor

- No ESI level, or no START category in mass-casualty mode: "Assign a triage level". The visit stays arrived.

## Scenarios

### Scenario: ESI 3 to waiting room

- **GIVEN** an arrived visit
- **WHEN** the @actor:triage-nurse records vitals and assigns ESI 3
- **THEN** the visit is triaged and queued in the waiting room by ESI and arrival time

### Scenario: ESI 1 straight to resuscitation

- **GIVEN** an arrived visit
- **WHEN** the @actor:triage-nurse assigns ESI 1
- **THEN** the patient is directed to a resuscitation box and the @actor:ed-charge-nurse is alerted

### Scenario: START in mass-casualty mode

- **GIVEN** mass-casualty mode on
- **WHEN** the @actor:triage-nurse triages an arrival
- **THEN** a START category is asked for instead of ESI

### Scenario: no level

- **GIVEN** an arrived visit
- **WHEN** the @actor:triage-nurse saves without a level
- **THEN** the message "Assign a triage level" is shown and the visit stays arrived
