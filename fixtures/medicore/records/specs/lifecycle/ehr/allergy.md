title: Allergy lifecycle
description: An allergy is unverified until a physician or pharmacist confirms or refutes it; a confirmed allergy can become inactive; any can be marked entered-in-error.
components: hospital-backend
---
## Purpose

An allergy recorded by anyone protects the patient at once; verification says how sure it is.

## States and transitions

- new → unverified (record-allergy by a @actor:nurse, or by a @actor:physician or @actor:pharmacist without verifying)
- new → confirmed (record-allergy by a @actor:physician or @actor:pharmacist who verifies it at once)
- unverified → confirmed (verified by a @actor:physician or @actor:pharmacist)
- unverified → refuted (verified as not an allergy by a @actor:physician or @actor:pharmacist)
- confirmed → inactive (a @actor:physician or @actor:pharmacist records it no longer applies)
- unverified → entered-in-error (mark-entered-in-error)
- confirmed → entered-in-error (mark-entered-in-error)

## Scenarios

### Scenario: nurse records

- **GIVEN** a patient reporting a penicillin allergy
- **WHEN** a @actor:nurse records it
- **THEN** it is unverified and active for prescribing checks

### Scenario: pharmacist confirms

- **GIVEN** an unverified allergy
- **WHEN** a @actor:pharmacist verifies it
- **THEN** it is confirmed

### Scenario: nurse cannot verify

- **GIVEN** an unverified allergy
- **WHEN** a @actor:nurse tries to confirm it
- **THEN** it stays unverified
