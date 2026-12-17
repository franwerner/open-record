title: View who is on duty
description: Clinical staff see who is on duty and on call, by site, service, unit and role, now or at a given time.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse physician resident-physician
---
## Purpose

Knowing who to call is part of patient safety. Visible to all clinical staff, for example a @actor:nurse, @actor:physician or @actor:resident-physician.

## Main flow

1. The user chooses a site and optionally a service, unit or role, and a time (now by default).
2. The on-duty and on-call people are shown with role and how to reach them, resolved as on-duty-resolution describes.

## Scenarios

### Scenario: now

- **GIVEN** night time at Hospital A
- **WHEN** a @actor:nurse asks who is on duty for general surgery
- **THEN** the on-site resident and the de llamado surgeon are shown

### Scenario: after swap

- **GIVEN** a swap approved for tonight
- **WHEN** the view is opened
- **THEN** the swapped-in person is shown
