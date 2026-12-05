---
title: Abandoned carts are measured
description: Carts that reach checkout but are not converted are counted per step, to see where customers leave.
status: accepted
serves: [specs/process/remind-abandoned-cart.md]
body-hash: 21bb837e2cae99428c3f671ce780e7aed82bb383751e49ff3d88ba370318b08b
---

## Context

About 70% of carts that reach checkout are never converted, and nobody could say where shoppers left: at
the address, at shipping prices, at payment, or after a failed card. A change to the shipping step in
spring was suspected of costing sales, but there was no number before or after it. Marketing also
wanted to know whether the abandoned-cart reminder (`specs/process/remind-abandoned-cart.md`) brings
anyone back.

## Decision

Carts that reach checkout but are not converted are counted per step.

- Checkout emits a metric each time a cart reaches a step for the first time:
  `checkout_step_reached_total{step}` with `step` one of `started`, `address`, `shipping`, `payment` and
  `placed`.
- A cart that reached `started` and is not converted within 24 hours counts once in
  `checkout_abandoned_total{last_step}`, labelled with the last step it reached.
- Payment failures that end a session are counted apart, with the provider's decline category, so a
  provider outage is not mistaken for shoppers leaving.
- Reminders sent and carts converted within 7 days after a reminder are counted as
  `cart_reminder_sent_total` and `cart_reminder_converted_total`.
- Metrics carry no cart id, email or account id; labels are limited to the step, the device class
  (`mobile`, `desktop`) and the currency.
- A dashboard shows the funnel per day and per week, and an alert fires when the share of carts lost at
  one step doubles against the previous 7 days.

## Alternatives

- **Only count orders and carts created.** Rejected: shows that shoppers leave, not where.
- **Product analytics in the browser only.** Rejected: blocked by many visitors' browsers, and it cannot
  see server-side failures such as a declined card.
- **Per-cart event logs kept for analysis.** Rejected: personal data for a question that counts answer.

## Consequences

- A change to a checkout step can be judged by the funnel before and after.
- The 24-hour window means a day's abandonment is known only the next day.
- Cardinality is bounded: 5 steps times 2 device classes times 3 currencies.
