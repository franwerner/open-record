---
title: Coupon lifecycle
description: The states of a coupon from scheduled to exhausted or expired.
status: accepted
components: [cart]
body-hash: c64d921d00b3f3e97eee92d99b0aa60cc8925fd7c699c30c850225e4bcfbf209
---

## Purpose

The states of a coupon, from scheduled before its start date to exhausted, expired or disabled, which
decide whether a code gives a discount.

## States and transitions

- scheduled → active (its start time is reached)
- scheduled → disabled (@actor:merchant cancels it before it starts)
- active → paused (@actor:merchant pauses it)
- paused → active (@actor:merchant resumes it before its end time)
- active → exhausted (its last allowed redemption is used by a placed order)
- exhausted → active (an order that used it is cancelled before the end time, freeing a redemption)
- active → expired (its end time is reached)
- paused → expired (its end time is reached)
- exhausted → expired (its end time is reached)
- active → disabled (@actor:merchant disables it for good)
- paused → disabled (@actor:merchant disables it for good)

## Scenarios

### Scenario: Only active coupons discount

- **GIVEN** coupons in `scheduled`, `active`, `paused` and `expired`
- **WHEN** @actor:customer applies each to a cart
- **THEN** only the `active` one gives a discount

### Scenario: Last redemption exhausts the coupon

- **GIVEN** an active coupon limited to 100 redemptions with 99 used
- **WHEN** an order using it is placed
- **THEN** the coupon is `exhausted` and the next attempt shows "This code has expired"

### Scenario: Cancellation frees a redemption

- **GIVEN** an exhausted coupon whose end time is next week
- **WHEN** an order that used it is cancelled
- **THEN** the coupon is `active` with one redemption available
