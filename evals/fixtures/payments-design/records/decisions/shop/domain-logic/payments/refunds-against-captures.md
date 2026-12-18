title: Refunds never exceed what was captured
description: A refund is issued against a captured payment, and the sum of its refunds never exceeds the captured amount.
---
## Context

Refunding more than was captured pays money the shop never received.

## Decision

A refund names the capture it returns money from. The refundable amount is the captured amount minus every refund already issued against it; a request above it is rejected.

## Alternatives

Refunding against the order total was dropped: an order can be captured in several parts.

## Consequences

Every refund checks the remaining refundable amount of its capture first.
