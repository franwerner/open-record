title: Standard administration times
description: Network-wide standard times: daily 08:00, every 12 h 08/20, every 8 h 06/14/22, every 6 h 00/06/12/18; ICU units can set their own.
components: medication-administration
---
## Purpose

Standard times let nurses group rounds and make due times predictable.

## Rule

| Frequency | Standard times |
|---|---|
| Daily | 08:00 |
| Every 12 hours | 08:00, 20:00 |
| Every 8 hours | 06:00, 14:00, 22:00 |
| Every 6 hours | 00:00, 06:00, 12:00, 18:00 |

- These apply network-wide.
- An ICU unit can set its own standard times, which apply to orders on that unit.

## Scenarios

### Scenario: every 8 hours

- **GIVEN** an every-8-hours order active on a general ward
- **WHEN** doses are scheduled
- **THEN** they are due at 06:00, 14:00 and 22:00

### Scenario: ICU own times

- **GIVEN** an ICU unit with every-8-hours times set to 07:00, 15:00, 23:00
- **WHEN** an every-8-hours order is scheduled there
- **THEN** doses are due at 07:00, 15:00 and 23:00
