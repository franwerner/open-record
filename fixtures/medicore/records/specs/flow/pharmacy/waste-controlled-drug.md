title: Waste a controlled drug
description: A nurse or pharmacist records the waste of a controlled drug with a witness; both sign and it enters the libro de control.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse pharmacist
---
## Purpose

Partly used or refused controlled doses are a diversion risk; every waste is witnessed. Recorded by a @actor:nurse or @actor:pharmacist.

## Main flow

1. The user records drug, lot, quantity wasted and reason.
2. A second @actor:nurse or a @actor:pharmacist witnesses and signs.
3. The waste is recorded in the libro de control.

## Errors facing the actor

- No witness signature: "A witness must sign". Nothing is recorded.

## Scenarios

### Scenario: witnessed waste

- **GIVEN** 5 mg of a 10 mg morphine ampoule given
- **WHEN** the @actor:nurse records 5 mg wasted and a second @actor:nurse signs
- **THEN** it is in the libro de control

### Scenario: no witness

- **GIVEN** a waste entry
- **WHEN** it is saved without a witness
- **THEN** the message "A witness must sign" is shown
