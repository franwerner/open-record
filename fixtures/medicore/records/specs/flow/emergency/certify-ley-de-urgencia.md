title: Certify a Ley de Urgencia activation
description: A physician certifies that the patient has a life-threatening condition under Chile's Ley de Urgencia; the ED visit carries the flag billing needs.
components: emergency billing staff-web
initiated-by: physician
---
## Purpose

Under Chile's Ley de Urgencia, a life-threatening emergency certified by a physician changes how the stay is financed. The ED records the certification; billing reacts to it.

## Main flow

1. The @actor:physician certifies, on an ED visit that is not closed, that the patient has a life-threatening condition, with the clinical reason and time.
2. The visit is flagged "Ley de Urgencia certified" with the certifying @actor:physician and time, and `ley-de-urgencia-certified` is published for billing.

## Errors facing the actor

- No clinical reason: "Give the clinical reason". Nothing is certified.
- Already certified: the certification and who made it are shown; it is not repeated.

## Scenarios

### Scenario: certified

- **GIVEN** an in-assessment ESI 1 patient
- **WHEN** the @actor:physician certifies a life-threatening condition with a reason
- **THEN** the visit is flagged with the @actor:physician and time, and `ley-de-urgencia-certified` is published

### Scenario: reason missing

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician certifies without a reason
- **THEN** the message "Give the clinical reason" is shown and nothing is certified

### Scenario: already certified

- **GIVEN** a visit already certified
- **WHEN** another @actor:physician opens the certification
- **THEN** the existing certification is shown and no second one is made
