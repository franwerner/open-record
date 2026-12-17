title: Record the next-day follow-up call
description: A nurse phones each ambulatory patient the day after surgery and records the outcome: well, problem reported (with action), or not reached.
components: hospital-backend staff-web
initiated-by: nurse
---
## Purpose

The next-day call catches problems after ambulatory surgery. Done by a @actor:nurse.

## Main flow

1. The @actor:nurse opens the day's call list.
2. For each patient they call and record the outcome: well; a problem reported, with the action taken; or not reached.

## Branches

- **[2] not reached**: the call stays on the list for another attempt that day.

## Scenarios

### Scenario: well

- **GIVEN** yesterday's ambulatory patient on the list
- **WHEN** the @actor:nurse reaches them and they are well
- **THEN** the call is recorded and leaves the list

### Scenario: problem

- **GIVEN** a patient reporting bleeding
- **WHEN** the @actor:nurse records the problem and that they told them to come to the ED
- **THEN** both are recorded

### Scenario: not reached

- **GIVEN** a patient who does not answer
- **WHEN** the @actor:nurse records not reached
- **THEN** the call stays on the list
