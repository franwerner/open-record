title: PACS viewer opened with a short-lived single-use signed token
description: The radiologist opens images through a PACS viewer launch URL carrying a signed token valid 5 minutes, single use, bound to the user and the study.
serves: specs/flow/orders/write-radiology-report.md
depends-on: decisions/integration/integration/ris-pacs-hl7.md
---
## Context

Images stay in the PACS, but reports are written in MediCore; the radiologist must open the right images without a second login and without a reusable link.

## Decision

The PACS viewer is opened through a launch URL carrying a signed token that is valid for 5 minutes, usable once, and bound to the user and the study.

## Alternatives

- **Plain launch URLs.** Not chosen; the reasons were not recorded beyond the token's properties.

## Consequences

- MediCore and the PACS share the token signing scheme.
- Verification: tests that an expired, reused, or other-user token is refused.
