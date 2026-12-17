title: Supply schedules and flags
description: Daily at 10:00 the below-par replenishment list is created; daily, lots expiring within 60 days are flagged; nightly, reorder suggestions go to the ERP; cycle counts are flagged when due.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Routine supply work runs on a schedule. Triggered by @actor:clock.

## Trigger

Daily at 10:00, daily at 06:00, and nightly.

## Main flow

| When | What |
|---|---|
| Daily 10:00 | each sub-stock below par gets a requested replenishment up to par |
| Daily 06:00 | lots expiring within 60 days are flagged to the @actor:warehouse-clerk |
| Daily 06:00 | cycle counts due are flagged: OR and ICU weekly, other sub-stocks monthly, central warehouse quarterly |
| Nightly | reorder suggestions for central warehouses go to the @actor:erp as CSV over SFTP |

## Edge cases

- Consignment items are never in reorder suggestions.
- Running twice creates nothing twice.

## Scenarios

### Scenario: below par

- **GIVEN** 3B at 40 cannulas with par 100
- **WHEN** it is 10:00
- **THEN** a replenishment of 60 is requested

### Scenario: count due

- **GIVEN** the ICU count last done 7 days ago
- **WHEN** it is 06:00
- **THEN** the ICU count is flagged due
