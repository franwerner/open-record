---
title: Return status
description: The states of a return from requested to refunded or rejected.
status: accepted
components: [orders]
body-hash: ef705de46101acc18fc648bf8f4a391a6c003b436e8a260b652cab75f8719398
---

## Purpose

The states of a return, from the request by @actor:customer to the refund or its refusal
(specs/flow/request-a-return.md, specs/flow/approve-a-return.md).

## States and transitions

- requested → approved (@actor:support-agent approves the request)
- requested → rejected (@actor:support-agent rejects it with a reason)
- requested → cancelled (@actor:customer withdraws the request before a decision)
- approved → received (@actor:warehouse-staff scan the returned parcel and inspect its lines)
- approved → expired (no parcel arrives within 14 days of approval)
- received → refunded (@actor:payment-provider confirms the refund of the received lines)
- received → rejected (every line arrives damaged by use or is not the item sold, and @actor:support-agent refuses the refund)

## Scenarios

### Scenario: Return refunded

- **GIVEN** a return in `requested`
- **WHEN** it is approved, the parcel arrives, and the refund succeeds
- **THEN** the return goes through `approved` and `received` and ends `refunded`

### Scenario: Return never sent

- **GIVEN** a return approved 15 days ago with no parcel scanned
- **WHEN** the daily return check runs
- **THEN** the return is `expired` and no refund is made

### Scenario: Refund only after arrival

- **GIVEN** a return in `approved`
- **WHEN** no parcel has been received
- **THEN** the return cannot become `refunded`

### Scenario: Wrong item sent back

- **GIVEN** a return in `received` whose parcel holds an item the order never contained
- **WHEN** @actor:support-agent refuses the refund
- **THEN** the return is `rejected` and @actor:customer is emailed the reason
