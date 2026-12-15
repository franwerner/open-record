title: Add a patient to the waitlist
description: A receptionist puts a patient on the waitlist with specialty, clinician preference and latest acceptable date when no acceptable slot exists.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

When there is no acceptable slot, the patient should get the first one that frees up instead of calling back every day.

## Main flow

1. The @actor:receptionist enters specialty, clinician preference (a named clinician or any), site preference and the latest acceptable date.
2. The entry is created as waiting, in order of creation.

## Branches

- **[1] a first specialist visit**: an open referral for the specialty must be attached to the entry.

## Errors facing the actor

- Latest acceptable date in the past: "The latest acceptable date must be in the future". Nothing is created.
- First specialist visit without an open referral: "An open referral to <specialty> is required". Nothing is created.

## Scenarios

### Scenario: added to waitlist

- **GIVEN** no dermatology slot before the patient's latest acceptable date
- **WHEN** the @actor:receptionist adds them with any clinician and latest date in 30 days
- **THEN** a waiting entry is created

### Scenario: past date refused

- **GIVEN** a latest acceptable date of yesterday
- **WHEN** the entry is submitted
- **THEN** the message "The latest acceptable date must be in the future" is shown

### Scenario: referral required

- **GIVEN** a first cardiology visit and no open cardiology referral
- **WHEN** the @actor:receptionist adds the patient to the waitlist
- **THEN** the message "An open referral to cardiology is required" is shown
