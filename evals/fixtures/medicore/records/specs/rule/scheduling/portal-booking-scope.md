title: What the portal can book
description: The portal can book primary care, follow-ups with the same clinician and lab sample collection; first specialist visits are staff-only because they need a referral.
components: hospital-backend portal
---
## Purpose

Self-booking takes load off the front desk, but first specialist visits need a referral that staff check.

## Rule

- The @actor:patient or @actor:caregiver can book in the portal:
  - primary care appointments;
  - follow-ups with a clinician the patient has already seen in that specialty;
  - lab sample collection.
- First specialist visits are booked by staff only, and each consumes an open referral.

## Scenarios

### Scenario: primary care self-booked

- **GIVEN** a @actor:patient in the portal
- **WHEN** they look for a primary care appointment
- **THEN** open primary care slots are offered

### Scenario: follow-up with same clinician

- **GIVEN** a @actor:patient who has seen a dermatologist before
- **WHEN** they look for a dermatology appointment in the portal
- **THEN** only that dermatologist's slots are offered

### Scenario: first specialist visit not offered

- **GIVEN** a @actor:patient who has never seen a cardiologist
- **WHEN** they look for a cardiology appointment in the portal
- **THEN** no slots are offered and they are told a first specialist visit is booked by the clinic with a referral

### Scenario: lab sample collection self-booked

- **GIVEN** a @actor:caregiver in the portal
- **WHEN** they look for lab sample collection for the patient
- **THEN** open sample collection slots are offered
