title: Every printout from server-side HTML templates rendered with OpenHTMLtoPDF
description: All printouts (sentinel export, libro de control, presupuestos, prescriptions, discharge summaries, certificates) are server-side HTML templates rendered to PDF with OpenHTMLtoPDF; CSV with a plain writer.
serves: specs/flow/incidents/export-sentinel-events.md specs/flow/pharmacy/print-libro-de-control.md specs/flow/billing/estimate-elective-cost.md specs/flow/pharmacy/write-take-home-prescription.md
---
## Context

Many modules print legal or patient-facing documents. Label printing (wristbands, specimen labels) is separate, through the Zebra print agent.

## Decision

- Every printout is a server-side HTML template rendered to PDF with OpenHTMLtoPDF: the sentinel export, the libro de control, presupuestos, prescriptions, discharge summaries and certificates.
- CSV exports use a plain writer.

## Alternatives

None recorded.

## Consequences

- One template mechanism and one renderer to maintain.
- Verification: snapshot tests of each template.
