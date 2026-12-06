title: Rugged Zebra Android devices with built-in scanners
description: nurse-mobile runs on hospital-issued rugged Zebra TC5x Android devices, one per nurse on shift, scanning with the built-in scanner; the camera is not used for drug scanning.
serves: specs/rule/medication-administration/barcode-five-rights.md specs/quality/medication-administration/bedside-performance.md
---
## Context

Every dose needs a wristband and a drug scan, many times per shift.

## Decision

- nurse-mobile runs on hospital-issued rugged Zebra TC5x Android devices, one per nurse on shift.
- Scanning uses the built-in scanner; the camera is not used for drug scanning.

## Alternatives

- **Camera scanning on ordinary phones.** Not chosen for drug scanning.

## Consequences

- Device pool, charging and shift handover of devices must be managed.
- Verification: device test of scan speed before go-live.
