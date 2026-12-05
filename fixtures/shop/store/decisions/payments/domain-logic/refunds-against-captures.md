---
title: Refunds are made against captures
description: A refund points at one capture and can never exceed what that capture has left.
status: accepted
serves: [specs/flow/refund-an-order.md, specs/rule/refund-limits.md, specs/lifecycle/refund-status.md]
body-hash: 6377d1409411e6cab97b5011db4a2a4148f719f8cf7985a4deb17a841874cb95
---

## Context

An order can be captured in several parts when it ships in several parcels
(`decisions/payments/domain-logic/authorise-then-capture.md`), and @actor:payment-provider refunds only
against a specific capture, never against an order. When refunds were recorded against the order, two
@actor:support-agent refunds made minutes apart added up to more than one capture held, and the
provider rejected the second with a generic error support could not explain.

## Decision

A refund points at one capture and can never exceed what that capture has left.

- Refundable for a capture = captured amount − (succeeded refunds + refunds in progress) on that capture.
  Refunds in progress count, so two concurrent refunds cannot both pass the check.
- The check and the refund row are written in one transaction that locks the capture row.
- A refund on an order with several captures is split: payments fills it from the most recent capture
  first, then older ones, and creates one refund per capture used. The person asking sees one total.
- A refund is in the capture's currency, to the card that paid; it is never converted or sent elsewhere.
  Returning money in another form is store credit (`decisions/payments/domain-logic/store-credit-ledger.md`).
- A payment that is authorised but not captured is never refunded: it is voided, or the uncaptured
  amount is released.
- Who may refund how much, and until when, is in `specs/rule/refund-limits.md`.

## Alternatives

- **Refund against the order total.** Rejected: the provider refunds per capture, and the order total
  hides which capture still has money.
- **Let the provider reject over-refunds.** Rejected: the error comes after the request is made and
  cannot be explained to @actor:customer.
- **Allow refunds above the capture as goodwill.** Rejected: goodwill is store credit, not card money.

## Consequences

- The sum of refunds can never exceed what was captured, by construction.
- One refund request may become several provider refunds, each with its own status and webhook.
- Support sees refunds per capture in the back office, which takes a line of explanation.
