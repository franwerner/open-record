title: Imaging orders exchanged with the RIS/PACS over HL7 v2.5.1
description: HL7 v2.5.1 OMI^O23 out to the RIS; ORU^R01 or the study-available notification in; images stay in the PACS.
serves: specs/process/orders/send-imaging-orders.md specs/process/orders/receive-study-available.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

An external RIS/PACS schedules the modalities and holds the images; radiologists report in MediCore.

## Decision

- Imaging orders and cancellations go out as HL7 v2.5.1 OMI^O23.
- Study availability comes in as ORU^R01 or the RIS/PACS study-available notification.
- Images are never copied into MediCore; they stay in the PACS.

## Alternatives

None recorded.

## Consequences

- Radiologists need a way to open the images from MediCore: see the viewer launch token decision.
- Verification: integration tests with recorded OMI/ORU exchanges.
