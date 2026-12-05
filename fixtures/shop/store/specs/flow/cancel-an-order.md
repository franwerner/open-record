---
title: Cancel an order
description: A customer cancels an order that has not started fulfilment.
status: accepted
components: [orders, payments, inventory]
initiated-by: [customer]
body-hash: a334a9cecaebc69a000498ef9b662738e2eaba964b040ea991b8ada142c1d701
---

## Purpose

@actor:customer cancels an order that the warehouse has not started picking, and is released from the
payment at once (decisions/orders/domain-logic/cancel-until-picking.md).

## Main flow

1. @actor:customer opens the order and chooses "Cancel order".
2. The storefront asks for a reason from a fixed list and a confirmation.
3. The orders module checks that the status is `pending-payment`, `on-hold` or `confirmed`.
4. The orders module sets the status to `cancelled` and records the reason in the audit trail.
5. The inventory module releases the order's committed stock, which becomes available again.
6. The payments module voids the card authorisation with @actor:payment-provider.
7. @actor:customer sees the order as "Cancelled" and receives a cancellation email stating that no
   amount was charged.

## Branches

- **[3] Picking has started** → the cancellation is refused with `order_already_in_fulfilment`, and
  @actor:customer is told they can return the items after delivery.
- **[6] The void fails** → the order stays cancelled; payments retries the void, and the authorisation
  lapses on its own after about seven days if every retry fails.

## Errors facing the actor

- "This order is already being prepared and can no longer be cancelled. You can return it within 30
  days of delivery." (`order_already_in_fulfilment`)
- "This order has already been cancelled." (`order_already_cancelled`)

## Scenarios

### Scenario: Confirmed order is cancelled

- **GIVEN** an order in `confirmed` with 2 units committed in Leipzig
- **WHEN** @actor:customer cancels it with reason `changed_mind`
- **THEN** the order is `cancelled`, the 2 units are available again, the authorisation is voided and
  the cancellation email is sent

### Scenario: Cancellation after picking started is refused

- **GIVEN** an order whose first item was scanned for picking
- **WHEN** @actor:customer chooses "Cancel order"
- **THEN** the answer is `order_already_in_fulfilment` and the order stays in `picking`

### Scenario: Cancellation and picking at the same moment

- **GIVEN** an order in `confirmed`
- **WHEN** @actor:customer cancels it in the same instant @actor:warehouse-staff scan its first item
- **THEN** exactly one of the two succeeds, and the order is either `cancelled` with nothing picked or
  `picking` with the cancellation refused
