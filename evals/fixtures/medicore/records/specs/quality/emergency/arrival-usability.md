title: Walk-in arrival usability
description: A trained receptionist registers a walk-in ED arrival in 60 seconds or less.
components: hospital-backend staff-web
qualifies: specs/flow/emergency/register-ed-arrival.md
---
## Purpose

Arrival registration must not become the ED's first queue.

## Scenarios

### Scenario: walk-in registration

- **GIVEN** a trained @actor:receptionist and a registered patient walking in
- **WHEN** they register the arrival
- **THEN** it takes 60 seconds or less
- **MEASURE** time from opening the arrival form to the visit created, per participant
- **VERIFIED-IN** manual — usability testing before go-live
