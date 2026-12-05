---
title: Shipping countries
description: Which countries the store ships to, and which products cannot go to some of them.
status: accepted
components: [checkout]
body-hash: 0436d216783726364d2805c1bc17221b6293ae357f58fabd3276f504e7209c17
---

## Purpose

Says which countries the store ships to and which products cannot be sent to some of them, so an order
is never placed for a destination it cannot reach.

## Rule

- The store ships only to the countries listed in its settings, as ISO 3166-1 alpha-2 codes; today 12
  countries. @actor:merchant edits the list; nothing else does.
- A country can be added only when at least one @actor:carrier serves it, and the fallback tax table and
  the postal format table have an entry for it.
- A product may list countries it cannot be shipped to, for legal reasons or because no @actor:carrier takes them (for example
  lithium batteries sent by air, perfumes over 100 ml to the United States).
- An address outside the list is refused at address entry with `country_not_shipped`.
- A line excluded for the address's country is refused with `line_not_shippable` once the address is
  known, and again when the order is placed.
- Removing a country or adding an exclusion applies to addresses entered afterwards, never to orders
  already placed.

## Scenarios

### Scenario: Country not in the list

- **GIVEN** a store whose list does not include Brazil
- **WHEN** @actor:customer enters an address in Brazil
- **THEN** the address is refused with `country_not_shipped`

### Scenario: Product excluded for the destination

- **GIVEN** a perfume of 150 ml excluded for the United States
- **WHEN** @actor:customer enters an address in the United States with it in the cart
- **THEN** `line_not_shippable` names the perfume and the other lines can still be bought

### Scenario: Country removed while an order is in progress

- **GIVEN** an order already placed for Norway
- **WHEN** @actor:merchant removes Norway from the list
- **THEN** the placed order ships as normal and new addresses in Norway are refused
