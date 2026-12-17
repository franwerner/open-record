title: Slot search and booking latency
description: Slot search p95 within 1 s at 100 searches per second, and booking p95 within 1 s.
components: hospital-backend staff-web portal
qualifies: specs/flow/scheduling/book-appointment.md specs/flow/scheduling/self-book-appointment.md
---
## Purpose

Booking happens with a patient at the desk, on the phone or in the portal; finding and taking a slot must be quick.

## Scenarios

### Scenario: slot search

- **GIVEN** 100 slot searches per second across staff and portal
- **WHEN** a user searches for open slots
- **THEN** results are returned within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: booking

- **GIVEN** 100 slot searches per second across staff and portal
- **WHEN** a user books a slot
- **THEN** the appointment is booked within 1 s
- **MEASURE** p95 of server response time over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
