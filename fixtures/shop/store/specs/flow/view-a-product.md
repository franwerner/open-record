---
title: View a product
description: A customer opens a product page with its variants, price and availability.
status: accepted
components: [catalog, inventory]
initiated-by: [customer]
body-hash: fc2cf16b2452c6c6358bf7eaf1a190fb0e8c79e6ecba9e60197cd4216dec7770
---

## Purpose

@actor:customer opens a product page to see its images, description, variants, price and whether the
chosen variant can be bought now.

## Main flow

1. @actor:customer opens a product URL, such as `/p/slim-linen-shirt`.
2. The storefront serves the page from the CDN cache, or renders it from the storefront read model.
3. The page shows title, images, description, the option selectors (for example size and colour) and
   the price range in the shopper's currency.
4. @actor:customer picks a value for each option.
5. The page shows the selected variant's price, SKU and availability: "In stock", "Only 3 left" (5
   units or fewer) or "Out of stock".
6. The page enables "Add to cart" for an available variant, with a quantity selector up to the
   variant's maximum per order.

## Branches

- **[2] The product is not published, or does not exist** → the page answers 404 with links to search
  and the home page.
- **[5] The selected variant is out of stock** → "Add to cart" is disabled and the page offers the other
  available variants.
- **[5] A combination of options does not exist** → that option value is shown greyed out and cannot be
  selected.

## Edge cases

- Availability on a cached page may be up to 60 seconds old; the add-to-cart call checks it again.
- A price change or unpublish purges the cached page, so the next view shows the change.

## Scenarios

### Scenario: Low stock is shown

- **GIVEN** a variant with 3 units on hand and none reserved
- **WHEN** @actor:customer selects it
- **THEN** the page shows "Only 3 left" and "Add to cart" is enabled

### Scenario: Out-of-stock variant cannot be added

- **GIVEN** a variant with 2 units on hand and 2 reserved by checkouts in progress
- **WHEN** @actor:customer selects it
- **THEN** the page shows "Out of stock" and "Add to cart" is disabled

### Scenario: Unpublished product is not found

- **GIVEN** a product that was unpublished an hour ago
- **WHEN** @actor:customer opens its URL
- **THEN** the page answers 404
