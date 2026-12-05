---
title: Cart lifecycle
description: The states of a cart from created to converted or expired.
status: accepted
components: [cart]
body-hash: 65c1914268b3be8de44319af35e729d79872f2c5bfa48477bb481c8970d83b00
---

## Purpose

The states of a cart in Redis, from its creation to its conversion into an order, its merge into an
account cart, or its expiry after 30 days without change.

## States and transitions

- created → active (the first line is added)
- created → expired (no line is added within 30 days)
- active → checking-out (checkout starts and the cart's stock is reserved for 15 minutes)
- checking-out → active (the reservation expires, or the shopper goes back and changes the cart)
- checking-out → converted (the order is placed)
- active → abandoned (the cart has lines and no change for 24 hours)
- abandoned → active (the cart is changed again)
- abandoned → checking-out (checkout starts from the abandoned cart)
- active → merged (the anonymous cart is merged into an account cart on login)
- abandoned → merged (the anonymous cart is merged into an account cart on login)
- active → expired (30 days without change)
- abandoned → expired (30 days without change)

## Scenarios

### Scenario: Placing the order converts the cart

- **GIVEN** a cart in `checking-out`
- **WHEN** @actor:customer places the order
- **THEN** the cart is `converted` and a new empty cart is used for the next add

### Scenario: Reservation lapse returns the cart to active

- **GIVEN** a cart in `checking-out` whose reservation was made 15 minutes ago
- **WHEN** the reservation expires
- **THEN** the cart is `active` with its lines intact and nothing reserved

### Scenario: Abandoned cart expires

- **GIVEN** a cart in `abandoned` last changed 30 days ago
- **WHEN** its TTL elapses
- **THEN** the cart is `expired` and no longer found by its cookie or its owner
