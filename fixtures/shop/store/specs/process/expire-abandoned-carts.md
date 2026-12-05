---
title: Expire abandoned carts
description: Carts untouched for longer than the expiry period are deleted.
status: accepted
components: [cart]
initiated-by: [scheduler]
body-hash: e93cd050e555ca4a79b1ada327b5b1f23c7564f9f912f8702104b8ccdcdec6ec
---

## Purpose

Remove carts nobody has touched for 30 days, with their indexes, so Redis holds only carts that may still
be used and expired carts are counted.

## Trigger

@actor:scheduler starts the job every day at 03:00 UTC.

## Main flow

1. The job reads from the sorted set `carts:by_updated` the cart ids whose last change is more than 30
   days old, 1,000 at a time.
2. For each id, the job checks whether the cart key still exists in Redis.
3. For a cart that still exists and has not changed since step 1, the job deletes it, its
   `cart:owner:<account_id>` index entry and its entry in `carts:by_updated`, in one Redis transaction.
4. For a cart the 30-day TTL already removed, the job deletes only its index entries.
5. The job counts each deleted cart in `cart_expired_total`, labelled `abandoned` when it had lines and
   `empty` when it had none.
6. The job repeats from step 1 until no id older than 30 days remains, and records how many carts it
   removed.

## Edge cases

- A cart changed between steps 1 and 3 has a newer `updated_at`; the transaction is discarded and the
  cart is kept.
- Carts in state `converted` or `merged` are removed by their own 24-hour TTL and only their index
  entries are cleaned here.

## Scenarios

### Scenario: Cart untouched for 31 days is removed

- **GIVEN** a cart with 2 lines last changed 31 days ago
- **WHEN** the job runs
- **THEN** the cart, its owner index entry and its sorted-set entry are gone and
  `cart_expired_total{kind="abandoned"}` grows by 1

### Scenario: Recently changed cart is kept

- **GIVEN** a cart last changed 29 days ago
- **WHEN** the job runs
- **THEN** the cart is unchanged

### Scenario: Index left by the TTL is cleaned

- **GIVEN** an id in `carts:by_updated` whose cart key the TTL already removed
- **WHEN** the job runs
- **THEN** the id is removed from `carts:by_updated` and no cart is counted twice
