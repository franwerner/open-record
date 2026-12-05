---
title: A payment challenge only for high risk
description: A strong customer authentication challenge is requested only when the provider or the fraud score asks for it.
status: accepted
serves: [specs/flow/pay-by-card.md, specs/process/screen-orders-for-fraud.md]
body-hash: eab12353ba8b860080492eee28dafe7fe909550b35d741c616d5440e903eb79d
---

## Context

Strong authentication of the cardholder (3-D Secure) moves fraud liability to the card issuer but costs
conversion: in our tests, 9% of challenged payments were abandoned. Challenging every payment would lose
those sales; challenging none would leave us liable for fraud and, in the EEA, refused by issuers that
require authentication. @actor:payment-provider returns a fraud score from 0 to 99 with every
authorisation request and tells us when the issuer requires a challenge.

## Decision

A 3-D Secure challenge is requested only when the provider or the fraud score asks
for it.

- A challenge is requested when the provider answers `challenge_required` (the issuer or regulation
  demands it), or when the fraud score is 40 to 89.
- Below 40, payments asks the provider for an exemption from authentication (low risk or low value);
  if the issuer refuses the exemption, the provider asks for a challenge and the first rule applies.
- At 90 and above, there is no challenge: the payment is refused, as set in
  `specs/process/screen-orders-for-fraud.md`.
- The challenge runs in the provider's modal on the payment step. @actor:customer or @actor:guest has 15
  minutes to complete it; an abandoned or failed challenge fails the payment with
  `payment_challenge_failed`, and the order stays `pending-payment`.
- Thresholds are settings, reviewed monthly against fraud and abandonment numbers.

## Alternatives

- **Challenge every payment.** Rejected: about 9% of challenged payments are abandoned.
- **Never ask for a challenge ourselves.** Rejected: liability for fraud on risky payments stays with us.
- **Our own risk model.** Rejected: the provider sees far more payments than we do.

## Consequences

- Most low-risk payments complete without a challenge, and risky ones shift liability to the issuer.
- The thresholds trade fraud losses against abandoned payments, and need someone to watch both.
- The payment step must handle a modal that can take up to 15 minutes.
