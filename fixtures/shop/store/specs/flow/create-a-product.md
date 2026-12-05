---
title: Create a product
description: A merchant creates a product with its variants, starting unpublished.
status: accepted
components: [catalog]
initiated-by: [merchant]
body-hash: f3f6dfabf2493bc94682308f09166d20e5433bbee26ab896ebd2c8d0222c1462
---

## Purpose

@actor:merchant adds a new product with its variants to the catalog; it starts unpublished so it can be
completed and checked before anyone can buy it.

## Main flow

1. @actor:merchant opens "Products > New product" in the back office.
2. @actor:merchant enters the title, the description and the handle, which defaults to the title in
   lower case with hyphens.
3. @actor:merchant chooses the primary category and up to four secondary ones.
4. @actor:merchant declares up to three option axes, such as size and colour, and their values.
5. The back office generates one variant row per combination of values, up to 100.
6. @actor:merchant enters for each variant its SKU, weight in grams and price in the base currency.
7. @actor:merchant uploads images, up to 12, and orders them.
8. @actor:merchant saves.
9. The catalog creates the product in state `draft` and its variants, and emits `product.created`.
10. The back office shows the product with a checklist of what is still missing to publish it.

## Branches

- **[4] No option axes are declared** → the product gets a single variant.
- **[5] Some combinations are not sold** → @actor:merchant removes those variant rows before saving.

## Errors facing the actor

- A SKU already used by another variant, including an archived one: "SKU already in use", on that row.
- A handle already used: "This URL is already taken", with a suggestion such as `slim-linen-shirt-2`.
- An image over 10 MB or not JPEG, PNG or WebP: "Images must be JPEG, PNG or WebP, up to 10 MB".
- More than 100 variants: "A product can have at most 100 variants".

## Scenarios

### Scenario: New product starts as a draft

- **GIVEN** @actor:merchant fills in a product with 2 sizes and 2 colours
- **WHEN** @actor:merchant saves it
- **THEN** a product in state `draft` with 4 variants exists and it is not on the storefront

### Scenario: Duplicate SKU is refused

- **GIVEN** a variant with SKU `SHIRT-LIN-M-NAVY` already exists
- **WHEN** @actor:merchant saves a new product with a variant of that SKU
- **THEN** nothing is created and the row shows "SKU already in use"

### Scenario: Saved without price

- **GIVEN** a new product whose variants have no price yet
- **WHEN** @actor:merchant saves it
- **THEN** the draft is saved and the checklist lists "Every variant needs a price"
