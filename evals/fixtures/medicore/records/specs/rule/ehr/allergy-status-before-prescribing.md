title: Allergy status before prescribing
description: A prescription cannot be signed until the patient has at least one allergy entry or an explicit 'no known allergies'.
components: hospital-backend
---
## Purpose

An empty allergy list is ambiguous: nobody asked, or there are none. Prescribing must never rely on that ambiguity.

## Rule

- A prescription for a patient can only be signed when the patient has at least one active allergy entry, or an explicit "no known allergies" entry.
- An unverified allergy counts as an entry.

## Scenarios

### Scenario: empty allergy list blocks

- **GIVEN** a patient with no allergy entries
- **WHEN** a @actor:physician tries to sign a prescription
- **THEN** signing is refused and the allergy entry is requested

### Scenario: no known allergies allows

- **GIVEN** a patient with "no known allergies" recorded
- **WHEN** a @actor:physician signs a prescription
- **THEN** it is signed

### Scenario: unverified allergy allows

- **GIVEN** a patient with an unverified penicillin allergy recorded by a @actor:nurse
- **WHEN** a @actor:physician signs a prescription
- **THEN** it is signed
