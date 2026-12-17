title: National registry pushes authenticated with mTLS
description: Pushes from the national health ID registry are accepted only over mutual TLS with the registry's client certificate.
serves: specs/process/patient-registry/receive-registry-notifications.md
---
## Context

The national registry pushes deaths and name changes to MediCore. A forged death notification would mark a living patient deceased.

## Decision

The integration engine accepts registry pushes only over mutual TLS, from the registry's client certificate. Duplicate deliveries are detected by the notification's identity and ignored, as receive-registry-notifications requires.

## Alternatives

None recorded. mTLS is what the registry offers.

## Consequences

- Certificate rotation with the registry has to be planned and monitored.
- Verification: a test that a push without the registry's certificate is rejected, and a test delivering the same push twice.
