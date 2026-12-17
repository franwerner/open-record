title: Adjust drug stock
description: A pharmacist or pharmacy technician corrects a stock count discrepancy with a reason; controlled drugs use resolve-count-discrepancy instead.
components: hospital-backend staff-web
initiated-by: pharmacy-technician pharmacist
---
## Purpose

Physical counts and recorded stock drift. Adjustments are explicit, explained and audited. Done by the @actor:pharmacy-technician or @actor:pharmacist.

## Main flow

1. The user enters the counted quantity of a lot at a location and a reason.
2. Stock is set to the counted quantity; the difference and reason are audited.

## Errors facing the actor

- A controlled drug: the adjustment is not offered; the discrepancy goes through resolve-count-discrepancy.
- No reason: "Give a reason". Nothing changes.

## Scenarios

### Scenario: adjusted

- **GIVEN** recorded stock of 40 and a count of 38
- **WHEN** the @actor:pharmacy-technician adjusts with reason "breakage"
- **THEN** stock is 38 and the difference is audited

### Scenario: controlled drug

- **GIVEN** a fentanyl lot
- **WHEN** an adjustment is attempted
- **THEN** it is not offered
