title: Bed lifecycle
description: A bed is available, assigned, occupied, held during leave, dirty, being cleaned, or blocked.
components: hospital-backend
---
## Purpose

The bed board shows what each bed can be used for right now.

## States and transitions

- new → available (the @actor:system-administrator configures the bed)
- available → assigned (assign-bed, including the day-before reservation of an elective admission)
- assigned → available (the assignment is cancelled or moved to another bed)
- assigned → occupied (confirm-arrival-on-ward)
- occupied → held (grant-leave-of-absence)
- held → occupied (return-from-leave)
- occupied → dirty (the patient leaves the bed: discharge, transfer, or after a death once the body has been removed)
- dirty → cleaning (the @actor:housekeeping-staff accepts the cleaning request)
- cleaning → available (mark-bed-clean)
- available → blocked (the @actor:bed-manager blocks it, with a reason)
- blocked → available (the @actor:bed-manager unblocks it)

## Scenarios

### Scenario: bed cycle

- **GIVEN** an available bed
- **WHEN** it is assigned, occupied, vacated, cleaned
- **THEN** it passes assigned, occupied, dirty, cleaning and available

### Scenario: held during leave

- **GIVEN** an occupied bed
- **WHEN** its patient goes on leave
- **THEN** the bed is held and cannot be assigned

### Scenario: dirty bed not assignable

- **GIVEN** a dirty bed
- **WHEN** the @actor:bed-manager tries to assign it
- **THEN** it stays dirty
