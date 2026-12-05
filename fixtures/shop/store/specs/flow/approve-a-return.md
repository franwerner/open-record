---
title: Approve a return
description: A support agent approves or rejects a return request and triggers the refund when items arrive.
status: accepted
components: [orders, payments]
initiated-by: [support-agent]
body-hash: 456226975217d0faaca75a570694ed0e9d31c00f96427cfc8f44ce2cd94c13b9
---

## Purpose

@actor:support-agent decides on a return request and, once the items are back and inspected, triggers
the refund against the original capture (decisions/payments/domain-logic/refunds-against-captures.md).

## Main flow

1. @actor:support-agent opens the queue of returns in `requested`, oldest first.
2. @actor:support-agent opens a return and sees its lines, reasons, comments, photos, delivery dates and
   the order's history.
3. @actor:support-agent approves the return.
4. The orders module sets the return to `approved`, creates a return label with @actor:carrier when the
   reason makes shipping free, and emails @actor:customer the label or the address to send to.
5. @actor:warehouse-staff scan the returned parcel at the warehouse and record each line as `resellable`
   or `damaged`.
6. The orders module sets the return to `received`; resellable units are put back on hand with a
   `return_restock` movement.
7. The payments module refunds the lines received, minus the return shipping cost when it applies, and
   the return becomes `refunded` when @actor:payment-provider confirms.
8. @actor:customer receives an email with the refunded amount.

## Branches

- **[3] @actor:support-agent rejects the return** → a reason is required, the return becomes
  `rejected`, and @actor:customer is emailed the reason.
- **[5] Nothing arrives within 14 days of approval** → the return becomes `expired` and
  @actor:customer is emailed.
- **[6] Fewer units arrive than requested** → only the units received are refunded, and the
  difference is noted on the return.

## Scenarios

### Scenario: Approved return is refunded on arrival

- **GIVEN** an approved return of 1 unit at 4,990 minor units, reason `changed_mind`, return shipping 495
- **WHEN** @actor:warehouse-staff record the unit as received and resellable
- **THEN** a refund of 4,495 minor units is made against the capture and the return becomes `refunded`

### Scenario: Refund never precedes arrival

- **GIVEN** a return in `approved`
- **WHEN** no parcel has been scanned at the warehouse
- **THEN** no refund exists for the return

### Scenario: Rejected return

- **GIVEN** a return in `requested` with no photos for reason `damaged`
- **WHEN** @actor:support-agent rejects it with the reason "no evidence of damage"
- **THEN** the return is `rejected` and @actor:customer receives that reason by email
