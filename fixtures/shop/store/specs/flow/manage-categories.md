---
title: Manage categories
description: A merchant creates, renames, moves and removes categories in the category tree.
status: accepted
components: [catalog]
initiated-by: [merchant]
body-hash: 789c288a68bf426960799d9c213a1a094b8639bfae1242b17dcc2223536dee14
---

## Purpose

@actor:merchant shapes the category tree the storefront navigates by: creating, renaming, moving and
removing categories without breaking links or losing products.

## Main flow

1. @actor:merchant opens "Catalog > Categories", which shows the tree.
2. @actor:merchant creates a category under a parent, with a name and a slug.
3. The catalog stores it with its materialised path and emits `category.created`.
4. @actor:merchant renames a category or changes its slug.
5. The catalog saves the change and keeps the old URL as a permanent redirect for 12 months.
6. @actor:merchant drags a category, with its subtree, under another parent.
7. The catalog rewrites the paths of the category and all its descendants in one transaction and emits
   `category.moved`.
8. @actor:merchant removes a category that has no subcategories.
9. The catalog moves its products to its parent category and deletes it.

## Branches

- **[8] The category has subcategories** → removal is refused with "Move or remove its subcategories
  first".
- **[9] A product had the removed category as its primary one** → the parent becomes its primary
  category.

## Errors facing the actor

- A move or creation that would make the tree deeper than 5 levels: "Categories can be at most 5 levels
  deep".
- Moving a category under one of its own descendants: "A category cannot be moved inside itself".

## Scenarios

### Scenario: Moving a subtree

- **GIVEN** "Linen shirts" under "Men > Shirts" with 12 products
- **WHEN** @actor:merchant moves "Linen shirts" under "Summer"
- **THEN** "Summer" lists those 12 products and the old URL redirects to the new one

### Scenario: Too deep

- **GIVEN** a category at level 5
- **WHEN** @actor:merchant creates a category under it
- **THEN** it is refused with "Categories can be at most 5 levels deep"

### Scenario: Removing a leaf category

- **GIVEN** a category with no subcategories and 4 products, under "Shirts"
- **WHEN** @actor:merchant removes it
- **THEN** the 4 products are listed under "Shirts" and the category is gone
