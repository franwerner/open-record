title: Clinical notes signed with PIN re-authentication; FEA only for legal documents
description: Notes are signed with a simple electronic signature (PIN re-authentication); advanced electronic signature (FEA) is used only for death certificates and other legal documents.
serves: specs/flow/ehr/sign-note.md specs/flow/ehr/co-sign-note.md
---
## Context

Every signed note, addendum and co-signature must be attributable to its author. Chilean law (Ley 19.799) distinguishes simple from advanced electronic signature (FEA).

## Decision

- Clinical notes, addenda and co-signatures are signed with a simple electronic signature: the user re-authenticates with a PIN at the moment of signing.
- FEA is used only for legal documents. The list is, for now: death certificates and injury reports (constatación de lesiones).

## Alternatives

- **FEA for every note.** Rejected: issuing and managing certificates for 6,000 staff is not manageable now.

## Consequences

- PIN management (set, reset, lockout) is needed for every clinician.
- Physicians who sign death certificates or injury reports need FEA certificates.
- Verification: a test that a note cannot be signed without a successful PIN re-authentication, and that a death certificate cannot be stored without a valid FEA signature.
