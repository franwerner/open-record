---
title: The category tree as materialised paths
description: Each category stores its full path from the root, so a subtree is one prefix query.
status: accepted
serves: [specs/flow/manage-categories.md, specs/flow/browse-a-category.md]
body-hash: 289e8cd6620cb55a55a0e82d61b98d7fc4755c60435a5269569bc3cba92081b7
---

## Context

Categories form a tree: `Clothing > Men > Shirts > Linen shirts`. The storefront lists a category with
every product of its descendants, breadcrumbs need the ancestors of a category, and
@actor:merchant moves subtrees a few times a year when the shop is reorganised. The tree holds about
400 categories, is at most 5 levels deep, and is read on almost every storefront request but written a
few times a week. An adjacency list (`parent_id` only) needed a recursive query for every category
listing, which took 40 to 80 ms under load.

## Decision

Each category row stores its materialised path from the root as a string of zero-padded ids:
`/000012/000047/000103/`. A category's own id is the last segment.

- All products of a subtree are found with one indexed prefix query: `path LIKE '/000012/000047/%'`.
- Ancestors for breadcrumbs come from splitting the path, with no extra query.
- `parent_id` and a `position` among siblings are kept alongside the path, for ordering in menus.
- The tree is limited to 5 levels and 2,000 categories; creating a sixth level is refused.
- Moving a category rewrites the path of the category and every descendant in one transaction, and
  emits one `category.moved` event so the read model and search index refresh the affected products.
- A product belongs to one primary category and up to four secondary ones; listings include both.

## Alternatives

- **Adjacency list with recursive queries.** Rejected: every listing pays a recursive CTE on the hottest
  read path.
- **Nested sets (left/right numbers).** Rejected: fast reads, but every insert renumbers a large part of
  the table, and concurrent edits are fragile.
- **A closure table.** Rejected: correct and flexible, but it stores one row per ancestor pair and needs
  more maintenance than a 400-node tree justifies.

## Consequences

- Category listings and breadcrumbs cost one indexed query each.
- A move is a write proportional to the subtree size; moving a 300-category subtree rewrites 300 rows.
- The path format is internal: the API exposes category ids and slugs, never the path string.
- The depth limit of 5 is enforced in code and checked by `specs/flow/manage-categories.md`.
