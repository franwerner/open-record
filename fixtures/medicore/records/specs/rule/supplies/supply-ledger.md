title: Supply stock ledger
description: Supply stock is tracked per location and lot as an append-only movement ledger; stock never goes negative; stock in transit between sites belongs to neither until received.
components: hospital-backend
---
## Purpose

Every supply movement is traceable, and the stock figures can be trusted.

## Rule

- Stock is tracked per location (central warehouse of each hospital, ward and OR sub-stocks) and per lot.
- Every movement (receipt, replenishment, consumption, issue, return, adjustment, transfer, quarantine, discard) is recorded and never changed; corrections are new movements.
- Stock at a location never goes negative.
- Stock transferred between sites is in transit until received, and counts at neither site meanwhile.

## Scenarios

### Scenario: negative refused

- **GIVEN** 3 units of an item on ward 3B
- **WHEN** 4 are consumed
- **THEN** the fourth is refused

### Scenario: in transit

- **GIVEN** 20 units sent from Hospital A to Hospital B
- **WHEN** they have not been received
- **THEN** they count at neither site
