title: Stock transfer lifecycle
description: A transfer between hospitals is dispatched, in transit, and received at the destination.
components: hospital-backend
---
## Purpose

Stock moving between hospitals is accounted for at every moment.

## States and transitions

- new → dispatched (transfer-between-sites at the origin)
- dispatched → received (received at the destination; stock lands there)
- dispatched → returned (sent back to the origin before receipt)

## Scenarios

### Scenario: received

- **GIVEN** a dispatched transfer of 20 units
- **WHEN** the destination receives 20
- **THEN** it is received and the destination has 20 more

### Scenario: in transit

- **GIVEN** a dispatched transfer
- **WHEN** both sites check stock
- **THEN** neither counts it
