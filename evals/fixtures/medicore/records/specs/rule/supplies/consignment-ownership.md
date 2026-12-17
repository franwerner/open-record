title: Consignment ownership
description: Consignment implants belong to the supplier until implanted; they are tracked but never counted or valued as hospital stock.
components: hospital-backend
---
## Purpose

Implant suppliers leave stock on consignment; the hospital only buys what it uses.

## Rule

- A consignment item belongs to its supplier until it is implanted.
- It is tracked per location, lot and UDI, but never counted or valued as hospital stock and never included in reorder suggestions.
- On implant, it becomes the hospital's and is consumed in the same step.

## Scenarios

### Scenario: not in stock value

- **GIVEN** 10 consignment knee prostheses in the OR
- **WHEN** the stock value is reported
- **THEN** they are not included

### Scenario: implanted

- **GIVEN** a consignment prosthesis
- **WHEN** it is implanted
- **THEN** it becomes hospital-owned and is consumed against the patient
