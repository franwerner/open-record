---
title: Payment status
description: The states of a payment from created through authorised and captured to refunded.
status: accepted
components: [payments]
body-hash: dd3f81462e05a7852567560bfdcc7f85412cff5fca638e2a8d834fa396f0a297
---

## Purpose

The states one card payment goes through, from its creation at order placement to captured, refunded,
voided or failed.

## States and transitions

- created → challenge_required (the provider or the fraud score asks for a 3-D Secure challenge)
- created → authorised (the provider approves the authorisation)
- created → failed (the issuer declines, the provider fails, or the fraud score is 90 or above)
- challenge_required → authorised (the challenge is passed)
- challenge_required → failed (the challenge fails or is not completed within 15 minutes)
- authorised → partially_captured (a shipment of a split order is captured)
- authorised → captured (the only or last shipment is captured)
- authorised → voided (the order is cancelled before it ships)
- authorised → capture_failed (a capture fails permanently, or its three retries fail)
- partially_captured → captured (the last shipment is captured, or the rest of the order is cancelled and its authorisation released)
- partially_captured → capture_failed (a later shipment's capture fails permanently, or its retries fail)
- capture_failed → captured (@actor:support-agent captures it manually and it succeeds)
- captured → partially_refunded (refunds below the captured amount succeed)
- captured → refunded (refunds reach the captured amount)
- partially_refunded → refunded (further refunds reach the captured amount)

## Scenarios

### Scenario: Ordinary card payment

- **GIVEN** a payment in `created`
- **WHEN** the provider approves it and the single shipment is later captured
- **THEN** the payment goes `created`, `authorised`, `captured`, each step recorded as an event

### Scenario: Cancelled before shipping

- **GIVEN** a payment in `authorised`
- **WHEN** the order is cancelled before picking starts
- **THEN** the payment is `voided` and nothing can be captured or refunded on it

### Scenario: Late event does not move a payment back

- **GIVEN** a payment in `captured`
- **WHEN** a late `authorised` event arrives from the provider
- **THEN** the payment stays `captured` and the event is stored and flagged for review
