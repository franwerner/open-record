title: Medication order lifecycle
description: A medication order waits for verification (or is given under emergency override), is active, can be held, modified, rejected, discontinued or completed.
components: hospital-backend
---
## Purpose

Defines when a medication may be dispensed and given.

## States and transitions

- new → pending-verification (prescribe-medication)
- new → emergency-active (prescribe-medication, STAT or written in ED, ICU or operating rooms, first dose given under emergency override)
- pending-verification → active (verify-prescription by a @actor:pharmacist)
- pending-verification → rejected (the @actor:pharmacist rejects it, with a reason, back to the prescriber)
- emergency-active → active (verify-prescription within 60 minutes)
- emergency-active → on-hold (the @actor:pharmacist does not agree with it)
- active → pending-verification (the prescriber modifies it)
- active → on-hold (the prescriber holds it, or the @actor:pharmacist holds a restricted antimicrobial without infectious-disease approval at 48 hours)
- on-hold → active (resumed by the prescriber, or approval received)
- active → discontinued (the prescriber stops it; discharge, transfer out or death; antibiotic auto-stop at 7 days)
- on-hold → discontinued (the prescriber stops it; discharge, transfer out or death)
- active → completed (its duration ends)

## Scenarios

### Scenario: verified

- **GIVEN** a pending order
- **WHEN** the @actor:pharmacist verifies it
- **THEN** it is active

### Scenario: modified needs verification again

- **GIVEN** an active order
- **WHEN** the @actor:physician changes the dose
- **THEN** it is pending verification

### Scenario: rejected is final

- **GIVEN** a rejected order
- **WHEN** someone tries to verify it
- **THEN** it stays rejected; the prescriber writes a new one
