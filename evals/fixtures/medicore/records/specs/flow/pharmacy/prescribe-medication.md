title: Prescribe a medication
description: A physician or resident writes an inpatient medication order from the formulary, with dose, route, frequency, duration and indication; safety checks run and overrides need reasons.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

The medication order is where most medication safety is won or lost. Written by the @actor:physician or @actor:resident-physician.

## Main flow

1. The prescriber chooses a drug from the formulary, then dose, route, frequency, duration, indication, priority (routine or STAT) and, for as-needed drugs, the PRN condition. An infusion order also carries its minimum and maximum rate.
2. allergy-status-before-prescribing and prescribing-safety-checks run; alerts are answered as their severity requires.
3. They sign with PIN re-authentication. The order is pending verification, or emergency-active when the emergency override applies. `medication-ordered` is published.

## Branches

- **[1] a non-formulary drug**: only with an approved non-formulary request; otherwise the request is offered.
- **[3] a contraindicated alert overridden**: the order waits for the @actor:pharmacist agreement.

## Errors facing the actor

- Missing dose, route, frequency or indication: "Required: <list of missing fields>". Nothing is signed.
- Override without reason: "Give a reason to override". Nothing is signed.

## Scenarios

### Scenario: routine order

- **GIVEN** an admitted patient with no allergy alerts
- **WHEN** the @actor:physician prescribes ceftriaxone 1 g IV every 24 h for pneumonia
- **THEN** the order is pending verification

### Scenario: STAT in ED

- **GIVEN** an ED patient
- **WHEN** the @actor:resident-physician prescribes STAT morphine
- **THEN** the first dose can be given under emergency override

### Scenario: missing indication

- **GIVEN** a prescription without indication
- **WHEN** it is signed
- **THEN** the message "Required: indication" is shown
