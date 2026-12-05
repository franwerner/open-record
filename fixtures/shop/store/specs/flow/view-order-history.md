---
title: View order history
description: A customer lists their orders with status, items and tracking.
status: accepted
components: [orders]
initiated-by: [customer]
body-hash: 8a501919123edbc4ca0551da4a9b4fcdae0510d3014a1baec35100656f44bddd
---

## Purpose

@actor:customer sees every order they placed, newest first, with its status, items and tracking, so they
can follow a delivery or start a cancellation or return without contacting support.

## Main flow

1. @actor:customer opens "My orders" in their account.
2. The storefront lists their orders, newest first, 20 per page: order number, date placed, status,
   total with currency, and the first three item images.
3. @actor:customer opens one order.
4. The storefront shows its lines with snapshot prices, discounts, shipping, taxes and total, the
   shipping address, and the status history with dates.
5. For each shipment the storefront shows its status, @actor:carrier name, tracking number and a link to
   @actor:carrier's tracking page.
6. The storefront shows the actions the order allows: "Cancel order" before picking starts, "Return
   items" while a delivered line is within its 30-day window, "Download invoice" once it has shipped.

## Branches

- **[2] The account has no orders** → the page says "You have not placed any orders yet" with a link
  to the storefront.
- **[3] The order number belongs to another account** → the storefront answers "Order not found",
  the same as for a number that does not exist.

## Edge cases

- Orders placed as @actor:guest with the same email before the account existed are listed too, once
  the email is verified, as checkout ties orders without an account to their email.
- Orders older than seven years are no longer listed; they have been deleted.

## Scenarios

### Scenario: Following a split order

- **GIVEN** an order `SF-1004217` shipped in two parcels, one delivered and one in transit
- **WHEN** @actor:customer opens it from "My orders"
- **THEN** the page shows status "Partially shipped" and two shipments, each with its own tracking link

### Scenario: An order of another account is hidden

- **GIVEN** an order belonging to a different account
- **WHEN** @actor:customer opens `/account/orders/<its number>`
- **THEN** the page answers "Order not found" and shows nothing of the order

### Scenario: Cancel action disappears once picking starts

- **GIVEN** an order whose status changed from "Confirmed" to "Picking"
- **WHEN** @actor:customer opens it
- **THEN** no "Cancel order" action is shown and the page says the order is being prepared
