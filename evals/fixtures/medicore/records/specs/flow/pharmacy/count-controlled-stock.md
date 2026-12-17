title: Count controlled drug stock
description: Two people count a controlled-drug location together and both sign: two nurses at every shift change on wards, a pharmacist and a pharmacy technician daily at the vault.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse pharmacist pharmacy-technician
---
## Purpose

Controlled-drug counts prove nothing has been diverted. On wards two @actor:nurse staff count; at the vault a @actor:pharmacist and a @actor:pharmacy-technician.

## Main flow

1. The two counters open the count for the location; recorded quantities per drug and lot are shown.
2. They enter the counted quantities.
3. Both sign. If counted equals recorded, the count is closed.

## Branches

- **[3] counted differs from recorded**: a discrepancy is opened; the next count of this location cannot be signed until it is closed.

## Errors facing the actor

- Same person signing twice: "Two different people must sign". Nothing is saved.
- An open discrepancy at this location: "Discrepancy from <time> must be closed by the head of pharmacy". The count cannot be signed.

## Scenarios

### Scenario: shift count matches

- **GIVEN** ward stock of 10 morphine ampoules recorded
- **WHEN** the outgoing and incoming @actor:nurse count 10 and both sign
- **THEN** the count is closed

### Scenario: discrepancy

- **GIVEN** 10 recorded
- **WHEN** they count 9 and both sign
- **THEN** a discrepancy is opened

### Scenario: blocked by open discrepancy

- **GIVEN** an open discrepancy at the ward
- **WHEN** the next shift tries to sign their count
- **THEN** the message "Discrepancy from <time> must be closed by the head of pharmacy" is shown
