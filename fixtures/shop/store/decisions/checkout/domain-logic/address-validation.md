---
title: Addresses are validated before rates
description: A shipping address is validated and normalised before any shipping option is quoted.
status: accepted
serves: [specs/flow/enter-shipping-address.md]
body-hash: fd6e83b69dff298b815b57ca07f3573cc0c8f08d7570bfcbed0d4f63dbaaf2b1
---

## Context

Carriers quote and deliver against an address, and a misspelt street or a postal code from the wrong
city either fails the quote or, worse, quotes correctly and fails delivery. Before validation, 2.1% of
parcels came back as undeliverable, each costing the return postage plus a reshipment. Postal formats
differ per country, so a single form-level check cannot catch them.

## Decision

A shipping address is validated and normalised before any shipping option is quoted.

- The country must be one of the shipping countries (`decisions/checkout/domain-logic/shipping-countries-from-settings.md`);
  otherwise the address is refused at once with `country_not_shipped`.
- Required fields and the postal code format are checked per country from a format table (for example
  five digits in Germany, `A9A 9A9` in Canada). This check is local and always runs.
- The address is then sent to an address verification service behind an `AddressVerifier` port, with
  a 1-second timeout. It answers `valid`, `corrected` with a normalised address, or `invalid`.
- `corrected` shows both versions; @actor:customer picks one. `invalid` keeps the address editable and
  names the field the service doubts. Either way the person may keep the address as typed, which is
  recorded as `unverified` on the order.
- When the service times out, the local check alone decides and the address is marked `unverified`.
- Quoting uses only the address that passed these steps; changing it voids the shown options.

## Alternatives

- **Format checks only.** Rejected: they pass well-formed addresses that do not exist.
- **Refuse any address the service cannot confirm.** Rejected: new buildings and rural addresses fail
  verification and are real.
- **Validate after the order is placed.** Rejected: a wrong address would already have been quoted
  and charged for.

## Consequences

- Fewer parcels return undeliverable, and quotes are made for addresses the carriers recognise.
- One more external call and up to 1 second added to the address step.
- `unverified` addresses still reach fulfilment and are shown to @actor:warehouse-staff on the
  packing slip.
