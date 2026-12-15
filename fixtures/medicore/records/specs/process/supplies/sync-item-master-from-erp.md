title: Sync the item master from the ERP
description: Nightly, the ERP item master (item, GTIN, unit of issue) is applied; MediCore's clinical attributes are kept; new chargeable items without a price are flagged.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Items are defined in the @actor:erp; MediCore keeps them current. Triggered by @actor:clock.

## Trigger

Nightly, the ERP item master file over SFTP.

## Main flow

1. New items are created with item, GTIN and unit of issue; their clinical attributes are left for the @actor:warehouse-clerk to set.
2. Changed items are updated; MediCore's clinical attributes are never overwritten.

## Edge cases

- A failed file is alerted and the next night's file is applied.

## Scenarios

### Scenario: new item

- **GIVEN** a new item in the ERP
- **WHEN** the file is applied
- **THEN** it exists in MediCore awaiting clinical attributes

### Scenario: attributes kept

- **GIVEN** an item marked latex in MediCore
- **WHEN** the ERP changes its description
- **THEN** the description changes and latex stays
