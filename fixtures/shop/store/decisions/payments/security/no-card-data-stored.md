---
title: No card data is ever stored
description: "Card details go straight from the browser to the provider; the platform keeps only the provider's token and the last four digits."
status: accepted
serves: [specs/flow/pay-by-card.md, specs/flow/pay-with-saved-card.md]
body-hash: f4992bd5328ac77c559f122ad0874d0c5bc73cd2f1e1400726b7542db40a42bc
---

## Context

Storing, processing or even passing card numbers through our servers would put the whole platform in
the full scope of PCI DSS: quarterly network scans, a yearly on-site assessment and controls on every
system that touches the data. Shopfront is a small team with one database shared by all components;
keeping card data out of it is far cheaper than securing it. @actor:payment-provider offers hosted card
fields that post card details straight to it and return a token.

## Decision

Card details go straight from the browser to the provider; the platform keeps only the provider's token
and the last four digits.

- The card number, expiry and CVC are typed into the provider's hosted fields, an iframe served from the
  provider's domain. They never reach a Shopfront server, log, queue or database.
- The browser receives a single-use payment method token from the provider and sends only that token to
  checkout.
- For a saved card, payments stores the provider's reusable token, the card brand, the last four
  digits, the expiry month and year, and the provider's card fingerprint, used to spot the same card
  saved twice. Nothing else about the card is stored.
- The public API accepts no card fields; a request that contains a field named like a card number is
  refused with 400 and logged without its body.
- Log redaction treats provider tokens as secrets (`decisions/platform/observability/redact-personal-data-in-logs.md`).

## Alternatives

- **Collect card details in our own form and forward them.** Rejected: brings every server on the path
  into full PCI DSS scope.
- **Store encrypted card numbers to switch providers later.** Rejected: full scope again; the provider
  can export tokens to a new provider instead.
- **Redirect to a provider-hosted payment page.** Rejected: leaves the storefront for the whole payment
  step, which tested worse.

## Consequences

- Shopfront stays within the smallest PCI DSS self-assessment questionnaire (SAQ A).
- Saved cards exist only as long as the provider keeps their tokens; changing provider needs a token
  migration between the two providers.
- The card form's look is limited to what the hosted fields allow.
