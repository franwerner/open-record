---
title: Carriers report tracking by webhook
description: Shipment progress comes from carrier webhooks, with a daily poll for shipments that went quiet.
status: accepted
serves: [specs/process/handle-shipment-update.md, specs/lifecycle/shipment-status.md]
body-hash: 1d74bbc06b744823e2ca4c2f270c41ae357b5e63b50f35b77da4741b7011f2ce
---

## Context

Shopfront ships with three @actor:carrier integrations, and each parcel goes through five to ten
tracking events between label and delivery. Orders needs those events to move a shipment forward, to
mark an order delivered, and to start the 30-day return window. Polling every open shipment every 15
minutes would mean about 40,000 calls a day at current volume, close to one @actor:carrier's daily API quota,
while all three carriers can push events to a URL. Pushes get lost, though: one @actor:carrier dropped events
for six hours during an incident last year, and parcels looked stuck in `in-transit` for days.

## Decision

Shipment progress comes from @actor:carrier webhooks, with a daily poll as a safety net.

- Each @actor:carrier posts to `/v1/webhooks/carriers/<code>`. The request is verified with that
  @actor:carrier's signature scheme and shared secret; an unsigned or badly signed request gets `401` and is
  not applied.
- Each event is deduplicated on @actor:carrier's event id, kept for 30 days. A duplicate is answered `200`
  and ignored.
- @actor:carrier's status codes are mapped to the states of specs/lifecycle/shipment-status.md in one
  mapping table per @actor:carrier. An unknown code is stored on the shipment, raises a warning in the logs,
  and moves nothing.
- The webhook handler only stores the event and answers `200` within 2 seconds; applying it runs as a
  job (specs/process/handle-shipment-update.md).
- At 04:00 store time @actor:scheduler starts a poll of every shipment not in a terminal state that
  has had no event for 48 hours. The poll uses @actor:carrier's tracking API and applies new events
  through the same path as webhooks.
- A shipment with no event for 10 days after it entered `in-transit` is marked `lost`.

## Alternatives

- **Poll only.** Rejected: 40,000 calls a day, near one @actor:carrier's quota, and up to 15 minutes of delay.
- **A tracking aggregator service.** Rejected: a per-parcel fee and one more party holding addresses,
  for three carriers that all support webhooks.

## Consequences

- Tracking normally reaches the order page within a minute of the scan by @actor:carrier.
- A lost push is caught within about 72 hours by the daily poll, not sooner.
- Adding another @actor:carrier means a signature verifier and a status mapping, nothing in the order logic.
