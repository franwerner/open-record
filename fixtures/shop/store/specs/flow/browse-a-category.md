---
title: Browse a category
description: A customer lists the published products of a category, filtered and sorted.
status: accepted
components: [catalog]
initiated-by: [customer]
body-hash: 2782af54c2e6d41b56948f1aabff0c44b9a3d3f6d73b5048bfd3831c320e0797
---

## Purpose

@actor:customer lists the published products of a category and its subcategories, narrows them with
filters and sorts them, to find something to buy without knowing its name.

## Main flow

1. @actor:customer opens a category page, such as `/c/clothing/men/shirts`.
2. The storefront shows the category's name, its breadcrumb and its direct subcategories.
3. The storefront lists the published products of the category and all its descendants, 48 per page,
   sorted by the featured order @actor:merchant set.
4. Each product shows its main image, title, lowest price in the shopper's currency and an
   "Out of stock" badge when no variant is available.
5. @actor:customer applies filters: size, colour, price range and "in stock only".
6. The storefront updates the list and the count of matching products, and keeps the filters in the URL.
7. @actor:customer sorts by price ascending, price descending or newest.
8. @actor:customer moves to the next page or opens a product.

## Branches

- **[3] The category has no published products** → the page shows "No products here yet" and links to
  the parent category.
- **[5] No product matches the filters** → the list is empty with "No products match these filters" and
  a button to clear them.

## Edge cases

- A category slug that does not exist, or whose category was removed, answers 404; a category that was
  moved answers a permanent redirect to its new URL for 12 months.

## Scenarios

### Scenario: Listing includes products of subcategories

- **GIVEN** "Shirts" has a subcategory "Linen shirts" with 3 published products and 5 of its own
- **WHEN** @actor:customer opens "Shirts"
- **THEN** 8 products are listed

### Scenario: Unpublished products are never listed

- **GIVEN** a category with 10 published products and 2 drafts
- **WHEN** @actor:customer opens the category
- **THEN** 10 products are listed and the count says 10

### Scenario: Filtering by size and stock

- **GIVEN** a category where 4 products have size M and only 3 of them have size M in stock
- **WHEN** @actor:customer filters by size M and "in stock only"
- **THEN** 3 products are listed and the URL carries both filters
