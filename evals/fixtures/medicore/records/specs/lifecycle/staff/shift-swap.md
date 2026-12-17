title: Shift swap lifecycle
description: A swap is requested, agreed by the other person, then approved or rejected by the head nurse or chief of service.
components: hospital-backend
---
## Purpose

Defines when a swap takes effect.

## States and transitions

- new → requested (request-shift-swap)
- requested → agreed (the other staff member agrees)
- requested → declined (the other staff member declines)
- agreed → approved (the head nurse for nursing, or the chief of service for physicians, approves, and the checks pass)
- agreed → rejected (the approver rejects, or the checks fail)

## Scenarios

### Scenario: approved

- **GIVEN** an agreed nursing swap passing all checks
- **WHEN** the head nurse approves it
- **THEN** it is approved and the rota is amended

### Scenario: not agreed

- **GIVEN** a requested swap
- **WHEN** the approver tries to approve it
- **THEN** it stays requested until the other person agrees
