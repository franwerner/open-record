---
title: Choose a shipping option
description: A customer picks one of the shipping options and prices offered for the address and cart.
status: accepted
components: [checkout]
initiated-by: [customer]
body-hash: 0c17a973609540e51ce1f4f2bba4afd5ac28e962696f4866104eeb7424c52369
---

## Purpose

@actor:customer picks how the order travels, from options and prices quoted live for the validated
address and the cart's weight.

## Main flow

1. The system computes the parcel weight from the cart's variants and quantities, plus 200 g of packaging.
2. The system asks each @actor:carrier serving the destination for rates, in parallel, waiting at most 2 seconds each.
3. The system applies the free shipping threshold to the options it covers.
4. The system lists the options with service level, price in the cart's currency and estimated delivery dates, cheapest first.
5. @actor:customer picks one option.
6. The system stores the option's quote id, valid for 15 minutes, and updates the totals with shipping and its tax.

## Branches

- **[2] No @actor:carrier answers in time** → the options of the flat-rate table for the zone are listed instead.
- **[2] One @actor:carrier answers late** → its options are left out and the others are listed.
- **[3] The cart's subtotal reaches the free shipping threshold** → the cheapest standard option shows 0.00 and the others keep their price.

## Edge cases

- A cart whose weight exceeds the limit of every @actor:carrier (30 kg per parcel) shows no option and asks to contact support.
- Changing the cart from checkout discards the chosen option and quotes again.

## Errors facing the actor

- `shipping_option_expired` when the order is placed after the quote expired and the new price differs; the new price is shown and the option must be confirmed again.

## Scenarios

### Scenario: Options quoted live

- **GIVEN** a validated address in France and a cart weighing 1.4 kg
- **WHEN** the shipping step opens
- **THEN** standard, express and next-day options are listed with the carriers' prices for 1.6 kg

### Scenario: Carriers unavailable

- **GIVEN** no @actor:carrier answers within 2 seconds
- **WHEN** the shipping step opens
- **THEN** the flat-rate options for the address's zone are listed and one can be chosen

### Scenario: Expired quote with a new price

- **GIVEN** an option chosen 20 minutes ago whose price has since risen
- **WHEN** @actor:customer places the order
- **THEN** the order is refused with `shipping_option_expired` and the new price is shown
