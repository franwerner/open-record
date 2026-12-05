---
title: Webhook delivery
description: The states of one webhook delivery from queued to delivered or abandoned.
status: accepted
components: [notifications]
body-hash: 2878a0a43a86ea21ab2a4729b2cff21a50ac0731b1f2f5db743f47d039f2d3f9
---

## Purpose

One webhook delivery is the posting of one event to one endpoint; its states tell @actor:merchant and
the platform whether the event arrived, is being retried, or was given up.

## States and transitions

- queued → sending (a worker picks the delivery job)
- sending → delivered (the endpoint answers with a status from 200 to 299)
- sending → failed (timeout, connection error, redirect or any other status)
- failed → sending (the retry job finds `next_attempt_at` passed, under 24 hours after the first attempt)
- failed → abandoned (24 hours have passed since the first attempt, or the endpoint answered `410`)
- queued → abandoned (the endpoint was disabled before the delivery was attempted)
- abandoned → queued (@actor:merchant resends it from the delivery log, which restarts its 24-hour window)
- delivered → queued (@actor:merchant resends it from the delivery log, for a receiver that lost it)

## Scenarios

### Scenario: first attempt succeeds

- **GIVEN** a `queued` delivery
- **WHEN** the endpoint answers `204`
- **THEN** the delivery goes `queued` → `sending` → `delivered`

### Scenario: failure then success

- **GIVEN** a delivery that is `failed` after a `500`
- **WHEN** its retry gets `200`
- **THEN** it goes `failed` → `sending` → `delivered`

### Scenario: abandoned after 24 hours

- **GIVEN** a delivery `failed` since its first attempt 24 hours ago
- **WHEN** the retry job runs
- **THEN** it becomes `abandoned` and is not attempted again unless @actor:merchant resends it

### Scenario: endpoint disabled while queued

- **GIVEN** a `queued` delivery to an endpoint
- **WHEN** the endpoint is disabled
- **THEN** the delivery becomes `abandoned` without any attempt
