title: Offer a freed slot to the waitlist
description: When a slot is released, the first matching waitlist entry is offered it through the messaging gateway and the slot is held for 2 hours.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

A released slot goes to the patient who has waited longest for it. Recorded as initiated by @actor:clock; the actual trigger is the internal event below, and the 2-hour expiry is timed.

## Trigger

A slot is released by a cancellation or a reschedule, or an offer on it is declined or expires.

## Main flow

1. The waiting entries matching the slot (specialty, clinician preference, site preference, latest acceptable date not passed) are found, oldest first.
2. The oldest matching entry is offered the slot: the entry becomes offered, the slot becomes offered, and the offer is sent through @actor:messaging-gateway (SMS or WhatsApp, email if there is no mobile) and shown in the portal.
3. After 2 hours without acceptance, the entry is waiting again and the slot is offered to the next matching entry.

## Edge cases

- No matching entry: the slot stays open.
- The same release event delivered twice: only one offer is made.
- A slot starting in less than 2 hours is not offered; it stays open for staff booking.

## Scenarios

### Scenario: oldest entry offered

- **GIVEN** two waiting dermatology entries, created 10 and 5 days ago
- **WHEN** a dermatology slot is released
- **THEN** the 10-day-old entry is offered the slot and the slot is held

### Scenario: offer expires and moves on

- **GIVEN** an offer made 2 hours ago with no answer and another matching entry
- **WHEN** the 2 hours pass
- **THEN** the first entry is waiting again and the slot is offered to the other entry

### Scenario: no match

- **GIVEN** no matching waiting entry
- **WHEN** a slot is released
- **THEN** the slot stays open

### Scenario: duplicate release event

- **GIVEN** a release event already processed
- **WHEN** it is delivered again
- **THEN** no second offer is made
