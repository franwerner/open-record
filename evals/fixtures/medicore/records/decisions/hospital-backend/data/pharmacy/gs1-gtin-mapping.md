title: Drug barcodes: GS1 mapped through a pharmacy GTIN table
description: Commercial packs are read as GS1 (EAN-13, GS1 DataMatrix: GTIN, lot, expiry) and mapped to formulary products through a pharmacy-maintained table; repackaged doses carry Code 128 labels; an unknown GTIN blocks the scan.
serves: specs/rule/medication-administration/barcode-five-rights.md specs/flow/pharmacy/dispense-inpatient-medication.md
depends-on: decisions/integration/integration/zebra-print-agent.md decisions/hospital-backend/structure/barcode-parsing-library.md
---
## Context

Drug scans at dispensing and at the bedside must resolve to the formulary product on the order.

## Decision

- Commercial packs are read as GS1: EAN-13 or GS1 DataMatrix, for GTIN, lot and expiry.
- A table maintained by pharmacy maps each GTIN to a formulary product.
- Unit doses repackaged by the pharmacy get Code 128 labels printed by the site print agent.
- An unknown GTIN blocks the scan and is reported to the pharmacy.

## Alternatives

None recorded.

## Consequences

- New products need their GTIN mapped before first use.
- Parsing is done by the core barcode parsing library.
- Verification: tests that an unknown GTIN blocks, and that lot and expiry are read from DataMatrix.
