title: Admission request lifecycle
description: A request for a bed (from the ED, an elective admission, a transfer in, or a ward transfer) is pending, gets a bed, and is fulfilled or cancelled.
components: hospital-backend
---
## Purpose

Every bed need passes through one queue on the bed board, whatever its origin.

## States and transitions

- new → pending (an ED admission request, an elective admission due tomorrow, an accepted transfer in, or a ward transfer request)
- pending → bed-assigned (assign-bed)
- bed-assigned → pending (the bed assignment is cancelled)
- bed-assigned → fulfilled (confirm-arrival-on-ward)
- pending → cancelled (the requester cancels it, or the ED visit closes without admission)
- bed-assigned → cancelled (the requester cancels it, or the ED visit closes without admission)

## Scenarios

### Scenario: fulfilled

- **GIVEN** a pending request from the ED
- **WHEN** a bed is assigned and the @actor:nurse confirms arrival
- **THEN** the request is fulfilled

### Scenario: cancelled by ED outcome

- **GIVEN** a bed-assigned request from the ED
- **WHEN** the ED visit is closed as transferred
- **THEN** the request is cancelled and the bed becomes available

### Scenario: fulfilled is final

- **GIVEN** a fulfilled request
- **WHEN** someone tries to cancel it
- **THEN** it stays fulfilled
