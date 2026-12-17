title: Duplicate order warning
description: Ordering a test already ordered for the patient in the last 24 hours shows a warning; the clinician can proceed with a reason.
components: hospital-backend
---
## Purpose

Duplicate tests cost blood, money and time; sometimes a repeat is intended.

## Rule

- When a test is ordered and the same test was ordered for the patient in the last 24 hours (not cancelled), a warning names the earlier order and its status.
- The clinician can proceed with a reason, or cancel the new item.

## Scenarios

### Scenario: duplicate within 24 hours

- **GIVEN** a CBC ordered 10 hours ago
- **WHEN** a @actor:physician orders a CBC
- **THEN** a warning names the earlier order and its status

### Scenario: proceed with reason

- **GIVEN** the duplicate warning
- **WHEN** the @actor:physician proceeds with reason "control after transfusion"
- **THEN** the order is placed with the reason

### Scenario: after 24 hours

- **GIVEN** a CBC ordered 25 hours ago
- **WHEN** a CBC is ordered
- **THEN** no warning is shown
