title: Request a schedule change
description: A clinician requests a change to their own schedule; it waits for the scheduling coordinator, who applies or rejects it.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Clinicians know when their availability changes, but only the @actor:scheduling-coordinator changes schedules. The @actor:physician or @actor:resident-physician asks; the coordinator decides.

## Main flow

1. The @actor:physician describes the change they need (a new block, a changed block or an absence) for their own schedule.
2. The request lands in the @actor:scheduling-coordinator queue for that site. Nothing in the schedule changes.
3. The @actor:scheduling-coordinator applies it through define-clinician-schedule or block-schedule, or rejects it with a reason, and the @actor:physician is told the outcome.

## Errors facing the actor

- No description: "Describe the change you need". Nothing is sent.

## Scenarios

### Scenario: request applied

- **GIVEN** a @actor:physician requesting an absence next Friday
- **WHEN** the @actor:scheduling-coordinator applies it
- **THEN** next Friday is blocked and the @actor:physician sees the request as applied

### Scenario: request rejected

- **GIVEN** a pending request
- **WHEN** the @actor:scheduling-coordinator rejects it with a reason
- **THEN** the schedule is unchanged and the @actor:physician sees the reason

### Scenario: request does not change schedule

- **GIVEN** a request just sent
- **WHEN** a @actor:receptionist looks at the clinician's slots
- **THEN** they are unchanged
