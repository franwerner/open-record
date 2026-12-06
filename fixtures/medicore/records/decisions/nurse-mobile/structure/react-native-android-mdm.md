title: nurse-mobile in React Native, Android only, distributed by MDM
description: nurse-mobile is React Native (TypeScript), Android only, distributed through the hospital MDM; the scanner is read through the vendor's intent API in a small native module.
depends-on: decisions/nurse-mobile/structure/zebra-scanner-devices.md
---
## Context

The devices are hospital-issued Android scanners. React Native is the team's existing choice.

## Decision

- nurse-mobile is written in React Native with TypeScript.
- Android only.
- Distributed through the hospital's mobile device management (MDM), never through app stores.
- The built-in scanner is read through the vendor's intent API in a small native module.

## Alternatives

The alternatives considered were not recorded; React Native was already chosen for the team.

## Consequences

- One small native module per scanner vendor.
- Releases go through the MDM.
- Verification: the build pins React Native and targets Android only.
