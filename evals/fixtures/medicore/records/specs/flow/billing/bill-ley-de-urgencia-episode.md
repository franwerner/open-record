title: Bill a Ley de Urgencia episode
description: For an episode certified under Ley de Urgencia, the insurer is billed directly for the emergency stabilisation, and the patient's copayment follows the law; FONASA patients can finance it through the FONASA loan.
components: hospital-backend staff-web
initiated-by: billing-clerk
---
## Purpose

Ley de Urgencia changes who pays and how for a life-threatening emergency until stabilisation. Done by the @actor:billing-clerk.

## Main flow

1. The @actor:billing-clerk opens an account flagged Ley de Urgencia certified.
2. The charges up to stabilisation are claimed directly to the @actor:insurer under the Ley de Urgencia rules.
3. The patient's copayment is computed; a FONASA patient can finance it through the FONASA loan, recorded on the account.

## Scenarios

### Scenario: direct claim

- **GIVEN** an ED episode certified as Ley de Urgencia for an ISAPRE patient
- **WHEN** the @actor:billing-clerk bills it
- **THEN** the claim goes directly to the ISAPRE under Ley de Urgencia

### Scenario: FONASA loan

- **GIVEN** a FONASA patient with a Ley de Urgencia copayment
- **WHEN** the patient opts for the FONASA loan
- **THEN** it is recorded and the copayment is not collected at the desk
