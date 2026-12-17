title: Bono lifecycle
description: A bono is issued through I-Med at check-in, or pending when I-Med is down or the insurer is not on I-Med, and is used, cancelled or refunded.
components: hospital-backend
---
## Purpose

The electronic bono is how FONASA MLE and many ISAPREs pay outpatient care.

## States and transitions

- new → issued (the @actor:bono-provider issues it at check-in)
- new → pending (the @actor:bono-provider is down or the insurer is not on I-Med; check-in continues as payment pending)
- pending → issued (regularised within 72 hours)
- issued → used (the care it pays for is delivered)
- issued → cancelled (the appointment is cancelled before care)
- cancelled → refunded (the patient's copayment is returned)

## Scenarios

### Scenario: issued and used

- **GIVEN** a FONASA patient at check-in
- **WHEN** the @actor:bono-provider issues the bono and the visit happens
- **THEN** it is used

### Scenario: pending regularised

- **GIVEN** a pending bono from yesterday
- **WHEN** the @actor:billing-clerk regularises it
- **THEN** it is issued
