title: One GS1 and HIBCC parsing library in core
description: GS1 (EAN-13, DataMatrix) and HIBCC barcodes are parsed by one core library used by pharmacy, medication administration, surgery and supplies.
serves: specs/rule/medication-administration/barcode-five-rights.md specs/flow/surgery/record-intraoperative-nursing.md specs/flow/supplies/receive-supplies.md
---
## Context

Drug, supply and implant barcodes are read in four modules.

## Decision

One core library parses GS1 (EAN-13 and GS1 DataMatrix: GTIN, lot, expiry, serial) and HIBCC; pharmacy, medication administration, surgery and supplies use it.

## Alternatives

- **Parsing in each module.** Rejected.

## Consequences

- Verification: the library's tests with real samples from the suppliers in use.
