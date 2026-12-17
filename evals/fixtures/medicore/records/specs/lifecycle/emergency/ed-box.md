title: ED box lifecycle
description: An ED box is free, occupied, being cleaned or blocked.
components: hospital-backend
---
## Purpose

The tracking board shows which boxes can take a patient. A box is a treatment space in the ED.

## States and transitions

- new → free (the @actor:system-administrator configures the box)
- free → occupied (assign-box-and-physician places a patient in it)
- occupied → cleaning (the patient leaves the box)
- cleaning → free (mark-box-ready)
- free → blocked (the @actor:ed-charge-nurse blocks it, with a reason)
- blocked → free (the @actor:ed-charge-nurse unblocks it)

## Scenarios

### Scenario: box cycle

- **GIVEN** a free box
- **WHEN** a patient is placed in it and later leaves
- **THEN** the box is cleaning, and free once marked ready

### Scenario: occupied box not assignable

- **GIVEN** an occupied box
- **WHEN** the @actor:ed-charge-nurse tries to place another patient in it
- **THEN** it stays occupied by the first patient

### Scenario: blocked box not assignable

- **GIVEN** a blocked box
- **WHEN** the @actor:ed-charge-nurse tries to place a patient in it
- **THEN** it stays blocked
