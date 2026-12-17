title: Verify a prescription
description: A pharmacist reviews an order with its alerts and overrides, then verifies, rejects, or verifies with a recommendation; contraindicated overrides need explicit agreement.
components: hospital-backend staff-web
initiated-by: pharmacist
---
## Purpose

The @actor:pharmacist is the second professional check on every order.

## Main flow

1. The @actor:pharmacist opens the verification queue, STAT and emergency-active first, then by time.
2. They see the order, the patient's allergies, other orders, latest eGFR and weight, the alerts and the prescriber's override reasons.
3. They verify it (it becomes active), verify it with a recommendation to the prescriber, or reject it with a reason.

## Branches

- **[3] a contraindicated override**: verifying it records the @actor:pharmacist agreement explicitly.
- **[3] an emergency-active order the pharmacist disagrees with**: it is put on hold and the prescriber notified.

## Errors facing the actor

- Reject without reason: "Give a reason". Nothing changes.

## Scenarios

### Scenario: verified

- **GIVEN** a pending order
- **WHEN** the @actor:pharmacist verifies it
- **THEN** it is active and can be dispensed

### Scenario: major override reviewed

- **GIVEN** an order with a major interaction overridden
- **WHEN** the @actor:pharmacist opens it
- **THEN** the override and its reason are shown for review

### Scenario: rejected

- **GIVEN** a pending order with a dosing error
- **WHEN** the @actor:pharmacist rejects it with a reason
- **THEN** the prescriber is notified and the order is rejected
