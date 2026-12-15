title: Server time is authoritative; user-entered clinical times stored separately
description: Every ED event is stamped with server time; door-to-doctor is computed server-side; times typed by users are stored apart from the time of recording.
serves: specs/flow/emergency/start-ed-assessment.md specs/process/emergency/flag-long-waits.md
---
## Context

ED timings (door-to-doctor, re-triage intervals, observation hours) drive flags and are reported. Some times are typed by people after the fact: when a patient was noticed gone, when a hospital accepted a transfer, and every downtime record.

## Decision

- Every recorded ED event carries the server's time; client clocks are never trusted.
- Door-to-doctor and every interval are computed server-side from those times.
- Times typed by users are stored as clinical times, separate from the time the record was made; both are kept and shown.

## Alternatives

None recorded.

## Consequences

- Downtime records keep their real clinical times, as the downtime procedure requires.
- Verification: a test that a client-supplied timestamp cannot replace a server one.
