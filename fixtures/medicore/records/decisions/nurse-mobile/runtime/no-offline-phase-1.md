title: No offline mode in phase 1
description: nurse-mobile needs a connection; unsent entries stay as a local draft on the device but never sync later; outages are covered by the downtime procedure.
depends-on: decisions/hospital-backend/runtime/downtime-procedure.md
---
## Context

Nurses enter vitals, assessments and handovers at the bedside on phones.

## Decision

- nurse-mobile works only online in phase 1. Wards have guaranteed Wi-Fi.
- An entry that cannot be sent stays as a local draft on the device for the user to send when the connection is back; nothing is synchronised automatically later.
- Longer outages are covered by the downtime procedure.

## Alternatives

- **Offline entry with later synchronisation.** Rejected: conflict resolution on clinical data is a safety risk the team cannot design well now.

## Consequences

- Wi-Fi coverage on every ward is a hard dependency.
- Local drafts hold patient data on the device and must be protected.
