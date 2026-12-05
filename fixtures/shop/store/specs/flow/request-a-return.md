---
title: Request a return
description: A customer asks to return delivered items within the return window.
status: accepted
components: [orders]
initiated-by: [customer]
body-hash: 7cb896d3ea11d35fd85f3e4b53f4aa4a0d4e79949fe84eecf02283dad5ba2dce
---

## Purpose

@actor:customer asks to send back delivered items within 30 days of delivery
(specs/rule/return-window.md), and gets instructions and, where it applies, a return label.

## Main flow

1. @actor:customer opens a delivered order and chooses "Return items".
2. The storefront lists the order's lines that can still be returned, with the last day of each line's
   window; final-sale lines and lines past their window are shown greyed out with the reason.
3. @actor:customer selects lines and quantities and picks a reason for each from the fixed list.
4. @actor:customer adds an optional comment and, for `damaged` or `not_as_described`, up to 5 photos.
5. The orders module creates a return in `requested` with the selected lines and publishes
   `return.requested`.
6. @actor:customer sees the return with its number, its status "Requested", and the expected refund,
   with the return shipping cost deducted when the reason is not `damaged` or `not_as_described`.
7. @actor:customer receives an email confirming the request and saying that a decision follows within
   two working days.

## Branches

- **[2] No line can be returned** → the page explains why for each line, and no return can be created.
- **[3] Part of a line was already returned** → only the remaining quantity can be selected.

## Errors facing the actor

- "The return window for this item closed on 14 May." (`return_window_closed`)
- "This item was sold as final sale and cannot be returned." (`final_sale`)
- "You have already requested a return for this item." (`return_already_requested`)

## Scenarios

### Scenario: Return requested within the window

- **GIVEN** a line delivered 12 days ago, not final sale
- **WHEN** @actor:customer requests a return of 1 unit with reason `wrong_size`
- **THEN** a return in `requested` is created and the expected refund shows the line amount minus the
  return shipping cost

### Scenario: Return refused after 30 days

- **GIVEN** a line whose shipment was delivered 31 days ago
- **WHEN** @actor:customer tries to select it for return
- **THEN** it cannot be selected and the page shows `return_window_closed` with the closing date

### Scenario: Final-sale item excluded

- **GIVEN** a delivered order with one line from a category marked final sale
- **WHEN** @actor:customer opens "Return items"
- **THEN** that line is greyed out with the final-sale reason and the other lines can be selected
