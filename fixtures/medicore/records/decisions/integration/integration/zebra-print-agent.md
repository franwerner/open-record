title: Wristbands and specimen labels printed on Zebra printers through a per-site print agent
description: Wristbands and specimen labels are printed as ZPL on Zebra label printers through a small print agent per site run by the integration engine; barcodes are Code 128.
serves: specs/flow/inpatient/admit-patient.md specs/flow/inpatient/reprint-wristband.md specs/flow/orders/collect-specimen.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

Wristbands carry the barcode of MRN and stay id that bedside scanning depends on, and are printed at admission desks and on wards.

## Decision

- Wristbands and specimen labels are printed on Zebra label printers in ZPL.
- Each site has a small print agent, run by the integration engine, that receives print jobs and sends them to its printers.
- The barcode symbology is Code 128.
- Specimen labels are printed at the collection point (ward, ED, outpatient collection room) and carry the specimen id as barcode, plus patient name, MRN, tube type and priority.

## Alternatives

- **Browser printing.** Not chosen.
- **DataMatrix.** Not chosen: every scanner in use reads Code 128.

## Consequences

- A site's print agent is needed for admissions; its health must be monitored.
