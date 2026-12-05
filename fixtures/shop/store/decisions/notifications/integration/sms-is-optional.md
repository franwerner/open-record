---
title: SMS is optional
description: SMS is sent only for shipping updates and only when the customer gave a phone number and opted in.
status: accepted
serves: [specs/process/send-shipping-notification.md]
body-hash: c46c83acb01d663859e966687de7bcc8c9b1b0ff1b280bc86260ea57f0738632
---

## Context

SMS costs between 3 and 9 cents per message depending on the country, against about 0.1 cents
for an email, and it needs a valid phone number in international format, which checkout does not
require. Sending SMS also brings sender-registration rules that differ per country. Phone numbers
are personal data that most @actor:customer accounts never give. The one moment SMS clearly helps
is delivery: knowing a parcel is on its way and how to track it.

## Decision

SMS is sent only for shipping updates, and only when @actor:customer gave a phone number and opted
in to shipping SMS.

- The opt-in is off by default and set in `specs/flow/manage-notification-preferences.md` or by a
  checkbox at checkout next to the phone number field; @actor:guest can opt in for a single order.
- The messages are: the shipment has left, with its tracking link, and the shipment is out for
  delivery. Nothing else is ever sent by SMS: no marketing, no security codes (the second factor
  is TOTP, never SMS).
- Phone numbers are stored in E.164 format; a number that fails validation disables SMS for that
  order without blocking checkout.
- SMS goes through an `SmsSender` port with one provider adapter, on the same job queue as email;
  a failed SMS is retried up to 3 times, then dropped, because the email carries the same content.
- Every SMS ends with the stop keyword; a reply of STOP clears the opt-in.

## Alternatives

- **SMS for every transactional message.** Rejected: about 10 times the cost, and the email already
  carries the content.
- **No SMS at all.** Rejected: delivery updates by SMS reduce missed deliveries, which cost a
  re-delivery fee from @actor:carrier.
- **Push notifications through a mobile app.** Rejected: there is no app.

## Consequences

- SMS spend is bounded by shipments with opt-in, about 15% of them.
- The shipping email is always sent, so a lost SMS loses no information.
- Supporting a new country means checking its sender rules before enabling SMS there.
