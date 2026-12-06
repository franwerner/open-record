title: Update patient demographics
description: A receptionist updates contact and personal details; verified identity fields are locked and every change is kept in history.
components: patient-registry staff-web
initiated-by: receptionist
---
## Purpose

Contact details change; identity details verified by the national registry must not drift. The @actor:receptionist keeps the first current without touching the second.

## Main flow

1. The @actor:receptionist edits address, phones, email, next of kin or preferred language.
2. The system keeps every change in history (old value, new value, who, when) and publishes `demographics-updated`.

## Branches

- **[1] the field is a verified national ID, name or date of birth**: it is locked for the @actor:receptionist; it changes only through the national registry, or by the @actor:him-officer with a mandatory reason.
- **[1] a national ID is added to a newborn or a foreigner**: the RUT check digit is validated first; then the ID is checked with @actor:national-health-id as in register-patient, and single-patient-identity applies.

## Edge cases

- A change that leaves a field required by minimum-registration-data empty is refused.

## Errors facing the actor

- Attempting to edit a locked field: the field is read-only, with the note "Verified with the national registry".
- Removing the only contact phone: "At least one contact phone is required". Nothing is saved.
- Adding a RUT with a wrong check digit: "Invalid RUT: the check digit does not match". Nothing is saved and the national registry is not called.
- Adding a national ID that belongs to another record: "A patient with this national ID already exists", with a button to open it.

## Scenarios

### Scenario: address updated

- **GIVEN** an active record
- **WHEN** the @actor:receptionist changes the address
- **THEN** the new address is saved, the change appears in history with old and new value, user and time, and `demographics-updated` is published

### Scenario: verified name locked

- **GIVEN** a record whose name was verified with the national registry
- **WHEN** the @actor:receptionist opens it for editing
- **THEN** the name is read-only with the note "Verified with the national registry"

### Scenario: him-officer corrects a verified field

- **GIVEN** a record whose date of birth was verified
- **WHEN** the @actor:him-officer changes it with a reason
- **THEN** the change is saved and the reason is kept in history

### Scenario: national ID added to newborn

- **GIVEN** a newborn flagged "national ID pending"
- **WHEN** the @actor:receptionist adds a national ID the registry confirms
- **THEN** the ID is saved and the flag is removed

### Scenario: invalid RUT added to newborn

- **GIVEN** a newborn flagged "national ID pending"
- **WHEN** the @actor:receptionist adds RUT 12.345.678-0, whose correct check digit is 5
- **THEN** the message "Invalid RUT: the check digit does not match" is shown, the registry is not called and nothing is saved

### Scenario: last contact phone removed

- **GIVEN** a citizen record with one contact phone
- **WHEN** the @actor:receptionist removes it
- **THEN** the message "At least one contact phone is required" is shown and nothing is saved
