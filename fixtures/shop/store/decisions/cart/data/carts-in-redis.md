---
title: Carts live in Redis with a TTL
description: Carts are stored in Redis with a 30-day TTL, not in the relational database.
status: accepted
serves: [specs/lifecycle/cart-lifecycle.md, specs/process/expire-abandoned-carts.md]
depends-on: [decisions/platform/runtime/redis-for-caching.md]
body-hash: 34ecc9a8426e987c2bb819bf47c81e41f02d0fbdabad2a80393755e3d5dd0a9a
---

## Context

The storefront reads the cart on almost every page (the item count in the header) and writes it on
every add, quantity change and coupon. At peak that is about 1,500 reads and 200 writes per second.
Carts are short-lived and mostly abandoned: about 70% are never checked out. Keeping them in PostgreSQL
meant millions of rows written, updated and then deleted, a vacuum load on the database checkout depends
on, and a nightly cleanup of carts nobody would come back to.

## Decision

Carts are stored in Redis with a 30-day TTL, not in the relational database.

- One cart is one Redis hash under `cart:<cart_id>`, holding its lines (variant id and quantity), the
  saved-for-later list, the coupon codes, the owner (an account id or none), `created_at`,
  `updated_at`, `reminded_at` and the cart's state.
- Every write to a cart resets its TTL to 30 days; reads do not.
- A cart of @actor:customer is also indexed by `cart:owner:<account_id>`, so it is found from any
  device after login; a cart of @actor:guest is found by the signed cookie
  (`decisions/cart/data/cart-id-in-signed-cookie.md`).
- A sorted set `carts:by_updated` scores each cart id by its `updated_at`, for the abandoned-cart and
  expiry jobs.
- Redis runs with append-only persistence flushed every second and a replica; a cart is never copied to
  PostgreSQL until checkout turns it into an order.

## Alternatives

- **Carts in PostgreSQL.** Rejected: high write churn and cleanup on the main database for data that is
  mostly thrown away.
- **Carts in the browser only (local storage).** Rejected: no cart across devices, and abandoned-cart
  reminders would be impossible.
- **Redis without a TTL, with a cleanup job only.** Rejected: a failing job would let memory grow without
  bound; the TTL is the guarantee, the job is the bookkeeping.

## Consequences

- Cart reads and writes take under 2 ms and add no load to PostgreSQL.
- A cart untouched for 30 days disappears even if the expiry job is late.
- Redis is otherwise for caches whose loss costs nothing (`decisions/platform/runtime/redis-for-caching.md`);
  carts are the accepted exception: losing Redis entirely would empty every cart, which costs shoppers
  their selection but no money or order.
- Reporting on cart contents needs the cart events, not a SQL query.
