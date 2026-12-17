title: Record or verify an allergy
description: Physicians, nurses and pharmacists record allergies coded as SNOMED substances, or 'no known allergies'; only physicians and pharmacists verify.
components: hospital-backend staff-web nurse-mobile
initiated-by: physician nurse pharmacist
---
## Purpose

Allergies protect the patient from the moment anyone hears about them.

## Main flow

1. A @actor:physician, @actor:nurse or @actor:pharmacist records an allergy: the allergen as a SNOMED CT substance (drug substances are mapped to the pharmacy catalogue), the reaction and the severity; or records "no known allergies".
2. Recorded by a @actor:nurse, the allergy is unverified. A @actor:physician or @actor:pharmacist can verify it at once, making it confirmed.

## Branches

- **[2] verifying later**: a @actor:physician or @actor:pharmacist confirms or refutes an unverified allergy.
- **[1] recording an allergy when "no known allergies" is on file**: "no known allergies" is ended and the allergy recorded.

## Errors facing the actor

- No allergen or no reaction: "Required: <list of missing fields>". Nothing is saved.

## Scenarios

### Scenario: nurse records

- **GIVEN** a patient reporting an amoxicillin rash
- **WHEN** the @actor:nurse records it
- **THEN** an unverified allergy to amoxicillin with reaction rash is recorded

### Scenario: pharmacist verifies

- **GIVEN** an unverified allergy
- **WHEN** the @actor:pharmacist confirms it
- **THEN** it is confirmed

### Scenario: replaces no known allergies

- **GIVEN** a patient with "no known allergies"
- **WHEN** a @actor:physician records a latex allergy
- **THEN** "no known allergies" ends and the latex allergy is recorded
