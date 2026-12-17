title: Register a newborn
description: A nurse or receptionist registers a newborn linked to the mother's MRN; the record waits for its national ID.
components: hospital-backend staff-web
initiated-by: nurse receptionist
---
## Purpose

A newborn needs an MRN from birth so care, orders and medication can be recorded, long before the national ID is issued. A @actor:nurse in maternity or a @actor:receptionist registers it.

## Main flow

1. The @actor:nurse or @actor:receptionist chooses the mother, who must have an active record.
2. They enter date of birth, time of birth and sex; the name is optional.
3. The system issues the MRN, links the newborn to the mother, flags the record "national ID pending" and publishes `patient-registered`.

## Branches

- **[2] no name is entered**: the name defaults to "Newborn of <mother family name>".
- **[2] a multiple birth**: each newborn is registered separately, and default names become "Newborn A of <mother family name>", "Newborn B of <mother family name>" in order of registration.

## Edge cases

- When the national ID is later added, through update-patient-demographics or a registry notification, the "national ID pending" flag is removed and the link to the mother stays as a relationship.

## Errors facing the actor

- The chosen mother is deceased, merged or provisional: "Choose an active record for the mother". Nothing is created.

## Scenarios

### Scenario: newborn registered

- **GIVEN** a mother with an active record and family name Pérez
- **WHEN** a newborn is registered with date and time of birth and sex and no name
- **THEN** a record named "Newborn of Pérez" is created, linked to the mother, flagged "national ID pending", and `patient-registered` is published

### Scenario: twins named in order

- **GIVEN** a mother with an active record and family name Pérez
- **WHEN** two newborns are registered as a multiple birth without names
- **THEN** they are named "Newborn A of Pérez" and "Newborn B of Pérez" in order of registration

### Scenario: national ID added later

- **GIVEN** a newborn flagged "national ID pending"
- **WHEN** its national ID is added
- **THEN** the flag is removed and the link to the mother remains

### Scenario: mother not active

- **GIVEN** a mother whose record is provisional
- **WHEN** a newborn registration is submitted for her
- **THEN** the message "Choose an active record for the mother" is shown and nothing is created
