---
title: Shipping countries are a setting
description: The list of shipping countries is store configuration, checked at address entry, not code.
status: accepted
serves: [specs/rule/shipping-countries.md]
body-hash: c3c15e58a55e2426678f6e08fd94d78518e08f47d14be5f6591c4fc23ff6a771
---

## Context

The store started shipping to Germany and Austria and has added countries every few months; today it
ships to 12. Each addition used to be a code change and a deploy, and twice the storefront's country
dropdown and the server's check disagreed for a day. Some products also cannot go to some countries:
lithium batteries by air, perfumes over 100 ml to the United States.

## Decision

The list of shipping countries is store configuration, edited by @actor:merchant in settings, and
checked at address entry.

- Settings hold a list of ISO 3166-1 alpha-2 codes. The storefront's country list, the address check and
  the rating calls all read the same list through one `ShippingCountries` query.
- A product may carry a list of excluded countries. Those exclusions are checked against the cart's lines
  once the address is known, and again at placement.
- An address in a country not on the list is refused with `country_not_shipped` before validation or
  quoting. A line excluded for the address's country is refused with `line_not_shippable`, naming the
  line, and @actor:customer can remove it or change the address.
- Removing a country from the list does not affect orders already placed; it applies to the next
  address entered.
- Adding a country requires that at least one @actor:carrier serves it and that the fallback tax table and
  the postal format table have an entry for it; the settings page refuses the change otherwise.

## Alternatives

- **A hard-coded list.** Rejected: each change needed a deploy, and two copies drifted.
- **Derive the list from the carriers' coverage.** Rejected: carriers cover countries the store does not
  want to sell to, for tax or returns reasons.
- **Check only at placement.** Rejected: a refusal after address, shipping and payment is the worst
  moment to learn it.

## Consequences

- @actor:merchant opens a new country without a release.
- A country's prerequisites (a serving @actor:carrier, tax fallback, postal format) are checked by the settings page, not
  by a code review.
- Every checkout reads the setting; it is cached for 60 seconds, so a change takes up to a minute.
