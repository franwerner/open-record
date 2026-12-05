---
title: Stock is reserved when checkout starts
description: "Entering checkout reserves the cart's stock for 15 minutes."
status: accepted
serves: [specs/flow/review-and-place-order.md, specs/rule/no-overselling.md]
depends-on: [decisions/inventory/domain-logic/reservations-expire.md]
body-hash: 97152a6b65ea32ce257ee6d373a07d00fd257657c7511b2837cfb647079fa110
---

## Context

Stock is not reserved when an item is added to a cart (`decisions/cart/domain-logic/no-reservation-in-cart.md`),
so two shoppers can hold the last unit in their carts. Without a reservation during checkout, both
could spend minutes entering an address and a card and one of them would be refused at the very last
step. Reserving earlier, at add-to-cart, would lock stock in carts that live for 30 days.

## Decision

Entering checkout reserves every line of the cart for 15 minutes.

- The reservation is made when the checkout session is created, for each variant and quantity, against
  available stock (on hand minus active reservations) in the warehouses that can ship to the store's
  default country; the allocation to a warehouse is revised once the address is known.
- If any line cannot be reserved, checkout does not start: the cart shows which lines are short and how
  many units remain.
- The reservation is not extended by moving between steps. It expires 15 minutes after checkout starts
  and is released by the inventory job (`decisions/inventory/domain-logic/reservations-expire.md`).
- Placing the order commits the reservation to the order, in the same transaction that creates it.
- Placing an order after the reservation expired tries to reserve again: if stock is still there the
  order proceeds, otherwise it is refused with `reservation_expired` and the short lines.
- Leaving checkout and coming back within the 15 minutes reuses the same reservation.

## Alternatives

- **Reserve at add-to-cart.** Rejected: abandoned carts would lock stock for up to 30 days.
- **Reserve only at placement.** Rejected: the last unit is lost at the final step, after every other step
  was filled in.
- **A longer hold, 60 minutes.** Rejected: on a sale day, units would sit in abandoned checkouts for an
  hour while the product shows as out of stock.

## Consequences

- An order is never placed for more units than are available (`specs/rule/no-overselling.md`).
- Units in abandoned checkouts are unavailable for up to 15 minutes.
- Every checkout start writes reservation rows, and a job must release them on time.
