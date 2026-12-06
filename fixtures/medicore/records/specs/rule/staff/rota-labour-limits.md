title: Rota labour limits
description: Hard stops: at most 24 h continuous for physicians and 12 h for everyone else; at least 12 h rest after any shift and 24 h after a 24 h residency. Warning with a reason: more than 60 h in a week. A rota shift overlapping a clinic session warns.
components: staff scheduling
---
## Purpose

Exhausted staff make mistakes. Some limits are absolute; others need a reason to exceed.

## Rule

| Limit | Kind |
|---|---|
| Continuous work: at most 24 hours for physicians, 12 hours for everyone else | hard stop |
| Rest: at least 12 hours after any shift, 24 hours after a 24-hour residency | hard stop |
| More than 60 hours in a week | warning; the @actor:hr-scheduler gives a reason |
| A rota shift overlapping one of the person's clinic sessions in scheduling | warning |

- The same limits apply to swaps.

## Scenarios

### Scenario: nurse 13 h

- **GIVEN** a nurse on a 12-hour day shift
- **WHEN** an extra hour is added after it
- **THEN** it is refused

### Scenario: rest after residency

- **GIVEN** a physician finishing a 24-hour residency at 08:00 Tuesday
- **WHEN** they are assigned a shift starting 20:00 Tuesday
- **THEN** it is refused

### Scenario: 62 hours

- **GIVEN** a physician at 50 hours this week
- **WHEN** a 12-hour shift is added
- **THEN** a warning asks for a reason, and with one the shift is assigned

### Scenario: clinic overlap

- **GIVEN** a physician with a clinic session Wednesday 09:00-13:00
- **WHEN** a ward shift Wednesday 08:00-20:00 is assigned
- **THEN** a warning names the clinic session
