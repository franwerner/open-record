title: Send imaging orders to the RIS/PACS
description: Placed and cancelled imaging orders are sent through the integration engine to the external RIS/PACS, which schedules the modality.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

The RIS/PACS (@actor:pacs) schedules the modalities; it needs every imaging order and cancellation. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`order-placed` or `order-cancelled` for an imaging order.

## Main flow

1. The order, with patient, study, priority, clinical indication and safety check answers, is sent through the integration engine to @actor:pacs.
2. A cancellation is sent the same way.

## Edge cases

- The same event delivered twice sends one message.

## Scenarios

### Scenario: order sent

- **GIVEN** a placed CT order
- **WHEN** `order-placed` is published
- **THEN** the order reaches @actor:pacs with its priority and safety answers

### Scenario: cancellation sent

- **GIVEN** a placed CT order cancelled
- **WHEN** `order-cancelled` is published
- **THEN** the cancellation reaches @actor:pacs
