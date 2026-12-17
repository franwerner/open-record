title: Downtime procedure: paper forms plus read-only snapshots
description: When MediCore is down, clinical areas use paper downtime forms typed in afterwards with their real clinical times, and a read-only snapshot of the board and active patients refreshed every 5 minutes on one workstation per area.
---
## Context

The ED, inpatient wards and medication administration cannot stop when MediCore is unavailable. The same procedure applies to all of them.

## Decision

- **Paper downtime forms.** During an outage staff record on paper. Afterwards the records are typed in with their real clinical times, which are kept distinct from the time of entry.
- **Read-only snapshot.** One workstation per clinical area holds a read-only snapshot of its board and active patients, refreshed every 5 minutes while MediCore is up, readable when it is down.

## Alternatives

- **Paper only.** Rejected: staff would lose sight of who is in the department and their current state.
- **Snapshot only.** Rejected: clinical events during the outage still have to be recorded somewhere.

## Consequences

- Every clinical record must accept a clinical time earlier than its entry time, and show both.
- Snapshot workstations hold patient data locally; they must be protected as such and stay in Chile like everything else.
- The behaviour of entering downtime records (who, how late, how they are marked) still needs its own spec.
- Verification: a downtime drill, manual.
