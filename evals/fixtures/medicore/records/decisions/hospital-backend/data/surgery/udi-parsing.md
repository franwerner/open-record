title: Implant UDIs parsed as GS1 and HIBCC
description: Implant barcodes are parsed as GS1 or HIBCC UDIs, because some orthopaedic suppliers still label with HIBCC.
serves: specs/flow/surgery/record-intraoperative-nursing.md specs/flow/surgery/view-implant-register.md
depends-on: decisions/hospital-backend/structure/barcode-parsing-library.md
---
## Context

Every implant is scanned into the patient's implant register. Suppliers label with different UDI standards.

## Decision

Implant scans are parsed as GS1 UDI or HIBCC UDI, extracting device identifier, lot, serial and expiry.

## Alternatives

- **GS1 only.** Rejected: some orthopaedic suppliers still label with HIBCC.

## Consequences

- Parsing is done by the core barcode parsing library.
- Verification: tests with GS1 and HIBCC samples from the suppliers in use.
