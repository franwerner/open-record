title: Record implant use
description: When surgery registers an implant, the consignment item becomes implanted, the implant is consumed against the case, and supply-consumed is published.
components: supplies surgery
initiated-by: clock
---
## Purpose

One UDI scan in the OR serves the implant register, stock and billing. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

`implant-used` published by surgery when an implant is scanned into the patient's implant register.

## Main flow

1. A consignment item with that UDI becomes implanted; a hospital-owned item is consumed from the OR sub-stock.
2. `supply-consumed` is published against the surgical case.
3. Consignment items are added to the day's consignment usage.

## Edge cases

- The same event twice records one use.
- A UDI unknown to supplies is recorded as used and flagged to the @actor:warehouse-clerk.

## Scenarios

### Scenario: consignment implant

- **GIVEN** a consignment prosthesis in the OR
- **WHEN** surgery publishes `implant-used` for its UDI
- **THEN** it is implanted, consumed against the case, and on today's consignment usage

### Scenario: unknown UDI

- **GIVEN** a UDI not in supplies
- **WHEN** `implant-used` arrives
- **THEN** it is recorded and flagged to the @actor:warehouse-clerk
