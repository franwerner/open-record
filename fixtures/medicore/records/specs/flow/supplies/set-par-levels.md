title: Set par levels
description: Par levels are set per item for each ward and OR sub-stock.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

A par level is how much of each item a sub-stock should hold after replenishment. Set by the @actor:warehouse-clerk.

## Main flow

1. The unit's head nurse (a @actor:nurse role; the OR head nurse for OR sub-stocks) decides the par level of each item for their sub-stock, and for OR two-bin items the bin size.
2. The @actor:warehouse-clerk enters them on the head nurse's request, recording who requested the change.
3. The daily below-par list uses them.

## Scenarios

### Scenario: par set

- **GIVEN** ward 3B
- **WHEN** the par for IV cannulas is set to 100
- **THEN** 3B is topped up to 100 each day

### Scenario: OR bin

- **GIVEN** the OR sub-stock
- **WHEN** a two-bin size of 20 is set for sutures
- **THEN** an empty-bin scan requests 20
