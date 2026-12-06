title: Times stored in UTC with the site time zone
description: All times are stored in UTC together with the site's time zone; every site is America/Santiago.
---
## Context

Appointments, reminders, no-show marking and expiries all depend on local clock time, and Chile changes between summer and winter time.

## Decision

Times are stored in UTC, together with the time zone of the site they belong to. Every site is in `America/Santiago`; there is no Easter Island site. Local times shown to users and rules such as "24 hours before" or "at midnight" are computed in the site's time zone.

## Alternatives

None recorded.

## Consequences

- Daylight saving changes do not shift stored appointments.
- Adding a site in another time zone needs no schema change.
- Verification: tests across the daylight saving changeover.
