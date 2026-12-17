title: Perform the surgical safety checklist
description: The circulating nurse leads the WHO checklist: sign-in, time-out and sign-out, each item confirmed by the responsible team member.
components: hospital-backend staff-web
initiated-by: nurse
---
## Purpose

The checklist is a team conversation; MediCore records that it happened, item by item. Led by the circulating @actor:nurse with the @actor:surgeon and @actor:anesthesiologist.

## Main flow

1. **Sign-in** (before induction): identity, site, procedure, consent, marking, anesthesia check, allergies, airway, blood loss risk; confirmed by the @actor:nurse and @actor:anesthesiologist.
2. **Time-out** (before incision): team introduced, patient, site and procedure confirmed, critical events anticipated, antibiotic prophylaxis, imaging; confirmed by the @actor:surgeon, @actor:anesthesiologist and @actor:nurse.
3. **Sign-out** (before leaving): procedure recorded, counts reconciled, specimens labelled, equipment issues, recovery concerns; confirmed by the team.

## Errors facing the actor

- An item unconfirmed: "Confirm <item>". The phase is not complete.

## Scenarios

### Scenario: time-out complete

- **GIVEN** sign-in done
- **WHEN** all time-out items are confirmed
- **THEN** incision can be recorded

### Scenario: unconfirmed item

- **GIVEN** a time-out with antibiotic prophylaxis unconfirmed
- **WHEN** the @actor:nurse tries to complete it
- **THEN** the message "Confirm antibiotic prophylaxis" is shown
