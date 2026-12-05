---
title: Return window
description: Which items can be returned, and for how long after delivery.
status: accepted
components: [orders]
body-hash: 2b3a02fc1908f02aff054209419e371613c062e48ff75fc57656b466d0cec427
---

## Purpose

Says which delivered items @actor:customer can return and until when
(decisions/orders/domain-logic/returns-within-30-days.md).

## Rule

- An item can be returned until 23:59 store time on the 30th calendar day after the delivery date of the
  shipment that held it; day 1 is the day after delivery.
- With split shipments, each line's window runs from its own shipment's delivery date.
- Lines whose category was marked final sale when the order was placed cannot be returned; the flag is
  copied onto the order line and later changes to the category do not affect it.
- A line can be returned in part; the quantity requested across all its returns never exceeds the
  quantity delivered.
- A shipment never delivered (`lost`) has no return window; @actor:support-agent handles it as a
  replacement or refund.
- Only @actor:support-agent can accept a return after the window, with a recorded override reason.
- The window is checked when the request is made; an approved request is honoured even if the parcel
  arrives after day 30, within the 14 days allowed after approval.

## Scenarios

### Scenario: Last day of the window

- **GIVEN** a line delivered on 1 March
- **WHEN** @actor:customer requests its return on 31 March at 22:00 store time
- **THEN** the request is accepted

### Scenario: Day after the window

- **GIVEN** a line delivered on 1 March
- **WHEN** @actor:customer requests its return on 1 April
- **THEN** the request is refused with `return_window_closed`

### Scenario: Final-sale line

- **GIVEN** a line from a category marked final sale when the order was placed
- **WHEN** @actor:customer requests its return 3 days after delivery
- **THEN** the request is refused with `final_sale`
