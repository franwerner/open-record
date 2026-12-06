title: PRN limits and reassessment
description: A PRN dose respects the order's minimum interval and maximum daily dose as a hard stop; its effect is reassessed after 30 minutes for IV, IM or SC and 60 minutes for oral and other routes.
components: medication-administration
---
## Purpose

As-needed doses are given on the nurse's judgement; limits keep that judgement within what the prescriber ordered.

## Rule

- A PRN dose cannot be given before the order's minimum interval since the last dose.
- A PRN dose that would exceed the order's maximum daily dose (rolling 24 hours) is refused; only the prescriber can raise the maximum, by changing the order.
- The effect of each PRN dose is reassessed: 30 minutes after an IV, IM or SC dose; 60 minutes after an oral or other dose.

## Scenarios

### Scenario: too early

- **GIVEN** a PRN every 6 h given 4 hours ago
- **WHEN** the @actor:nurse tries to give another dose
- **THEN** it is refused, showing when the next dose is allowed

### Scenario: daily maximum

- **GIVEN** a PRN paracetamol maximum of 4 g in 24 h with 3.5 g given
- **WHEN** a 1 g dose is attempted
- **THEN** it is refused

### Scenario: IV reassessment

- **GIVEN** an IV PRN morphine dose given at 10:00
- **WHEN** it is 10:30
- **THEN** the reassessment is due
