title: Take-home prescription QR carries an Ed25519 signature
description: The QR code carries the prescription id and an Ed25519 signature over id, patient MRN, drugs and date, verified offline by our pharmacies; no public verification page in phase 1.
serves: specs/flow/pharmacy/write-take-home-prescription.md specs/flow/pharmacy/dispense-outpatient-prescription.md
---
## Context

Printed prescriptions can be forged or altered. Our pharmacies must detect it; outside pharmacies rely on the legal paper controls until the national e-prescription phase.

## Decision

- The QR code carries the prescription id and an Ed25519 signature over the id, patient MRN, drugs and date.
- Our pharmacies verify it offline against MediCore's public key.
- There is no public verification page in phase 1.

## Alternatives

- **A public verification page for outside pharmacies.** Not in phase 1.

## Consequences

- The signing key is a secret to protect and rotate; our pharmacies need the current public keys.
- Verification: tests that an altered drug or date fails verification.
