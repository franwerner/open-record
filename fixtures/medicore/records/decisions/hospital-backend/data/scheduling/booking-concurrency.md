title: Double booking prevented by unique constraint and optimistic locking
description: A database unique constraint on one active appointment per slot, plus optimistic locking on the slot, prevents double booking; the losing request sees 'no longer available'.
serves: specs/rule/scheduling/no-double-booking.md specs/flow/scheduling/book-appointment.md
depends-on: decisions/hospital-backend/data/scheduling/materialised-slots.md
---
## Context

Receptionists at different desks and patients in the portal can choose the same slot at the same moment.

## Decision

- A PostgreSQL unique constraint allows at most one active appointment per slot.
- The slot row carries a version for optimistic locking; a stale version fails the booking.
- The losing request is shown "This slot is no longer available".

## Alternatives

None recorded.

## Consequences

- No row locks are held while a user is choosing.
- Verification: a property-based test of no-double-booking including concurrent bookings.
