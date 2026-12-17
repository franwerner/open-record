title: Operating room lifecycle
description: An OR is available, in use, in turnover, being cleaned, cleaned, or blocked; the circulating nurse marks it ready.
components: hospital-backend
---
## Purpose

The OR board shows which rooms can take the next case.

## States and transitions

- new → available (the @actor:system-administrator configures the room)
- available → in-use (a patient enters the room)
- in-use → turnover (the patient leaves the room; a cleaning request goes to the OR cleaning team)
- turnover → cleaning (the @actor:housekeeping-staff accepts the request)
- cleaning → cleaned (the @actor:housekeeping-staff closes the request)
- cleaned → available (the circulating @actor:nurse marks the room ready)
- available → blocked (the @actor:or-scheduler blocks it, with a reason)
- blocked → available (the @actor:or-scheduler unblocks it)

## Scenarios

### Scenario: turnover cycle

- **GIVEN** a room in use
- **WHEN** the patient leaves, the room is cleaned and the @actor:nurse marks it ready
- **THEN** it passes turnover, cleaning, cleaned and available

### Scenario: not ready before nurse

- **GIVEN** a cleaned room
- **WHEN** the next patient is brought in
- **THEN** it stays cleaned until the @actor:nurse marks it ready
