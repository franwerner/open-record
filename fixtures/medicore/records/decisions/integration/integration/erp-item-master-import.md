title: Item master and supplier contacts imported from the ERP nightly
description: The ERP item master (item, GTIN, unit of issue) and supplier master (including the contact for consignment usage emails) arrive as a nightly SFTP file; supplier emails go through core's non-clinical email channel.
serves: specs/process/supplies/sync-item-master-from-erp.md specs/process/supplies/report-consignment-usage.md
depends-on: decisions/integration/structure/separate-integration-service.md decisions/hospital-backend/runtime/notification-inbox.md
---
## Context

Items and suppliers are defined in the @actor:erp.

## Decision

- A nightly SFTP file from the @actor:erp carries the item master (item, GTIN, unit of issue) and the supplier master, including each supplier's contact address for consignment usage.
- Emails to suppliers are sent through core's email channel, which is allowed because they are non-clinical; they never contain patient data.

## Alternatives

None recorded.

## Consequences

- A supplier contact changed in the ERP applies from the next night.
