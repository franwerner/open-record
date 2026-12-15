title: Publish on-duty changes
description: When a shift starts or ends, or a swap, absence or on-call change takes effect, on-duty-changed is published so alert routing and on-duty lookups follow.
components: hospital-backend
initiated-by: clock
---
## Purpose

Alert routing in other modules must follow who is on duty right now. Triggered by @actor:clock at shift boundaries, and by the internal changes below.

## Trigger

Every shift start and end; an approved swap, recorded absence or on-call change taking effect.

## Main flow

1. The on-duty holder for each affected role, site and service is recomputed.
2. `on-duty-changed` is published with role, site, service and the new holder.

## Edge cases

- Running twice for the same boundary publishes once.

## Scenarios

### Scenario: night starts

- **GIVEN** the night shift starting at 20:00
- **WHEN** it is 20:00
- **THEN** `on-duty-changed` is published for each role whose holder changed

### Scenario: absence

- **GIVEN** the pharmacist on duty recorded absent now
- **WHEN** the absence takes effect
- **THEN** `on-duty-changed` names the on-call @actor:pharmacist
