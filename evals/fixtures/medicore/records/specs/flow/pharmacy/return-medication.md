title: Return medication to the pharmacy
description: Unused doses come back to the pharmacy and are returned to stock or wasted, with a reason; controlled drugs follow the witness rule.
components: hospital-backend staff-web
initiated-by: pharmacy-technician pharmacist
---
## Purpose

Doses not given come back; usable ones return to stock, the rest are wasted and recorded. Handled by the @actor:pharmacy-technician or @actor:pharmacist.

## Main flow

1. The returned dose is scanned; its order and lot are shown.
2. It is returned to stock if sealed and in date, or wasted with a reason.

## Branches

- **[2] a controlled drug wasted**: waste-controlled-drug applies.

## Scenarios

### Scenario: returned to stock

- **GIVEN** a sealed unused tablet from a discontinued order
- **WHEN** the @actor:pharmacy-technician scans it back
- **THEN** pharmacy stock increases

### Scenario: wasted

- **GIVEN** an opened vial
- **WHEN** it is returned
- **THEN** it is wasted with a reason
