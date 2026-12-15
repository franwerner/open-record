title: Lab order lifecycle
description: A lab order is placed, collected, received and resulted, then acknowledged; it can be cancelled before receipt, and a rejected specimen sends it back for recollection.
components: hospital-backend
---
## Purpose

Defines where a lab order is, and when it can still be cancelled.

## States and transitions

- new → placed (place-order or place-order-set)
- placed → collected (collect-specimen)
- collected → received (receive-specimen accepts the specimen)
- collected → placed (receive-specimen rejects the specimen; a recollection is requested)
- received → resulted (every test of the order has a released result)
- resulted → acknowledged (review-and-acknowledge-results)
- placed → cancelled (cancel-order)
- collected → cancelled (cancel-order by the lab, with a reason)

## Scenarios

### Scenario: full path

- **GIVEN** a placed order
- **WHEN** it is collected, received, resulted and acknowledged
- **THEN** it passes each state in turn

### Scenario: rejected specimen

- **GIVEN** a collected order whose specimen is hemolysed
- **WHEN** the @actor:lab-technician rejects it
- **THEN** the order is placed again with a recollection requested

### Scenario: cannot cancel after receipt

- **GIVEN** a received order
- **WHEN** the ordering @actor:physician tries to cancel it
- **THEN** it stays received
