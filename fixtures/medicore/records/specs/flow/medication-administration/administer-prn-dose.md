title: Administer a PRN dose
description: The nurse gives an as-needed dose within its interval and daily maximum, recording the indication and pre-dose score, and reassesses its effect when due.
components: medication-administration nurse-mobile staff-web
initiated-by: nurse
---
## Purpose

PRN doses depend on the @actor:nurse's assessment; recording why and whether it worked closes the loop.

## Main flow

1. The @actor:nurse chooses a PRN order and records the indication and pre-dose score (for example pain 7/10).
2. prn-limits is checked; then the dose is given as in administer-dose.
3. When the reassessment is due, the @actor:nurse records the effect (for example pain 3/10).

## Errors facing the actor

- Too early: "Next dose allowed at <time>". Nothing is given.
- Over the daily maximum: "Maximum daily dose reached; the prescriber must change the order". Nothing is given.

## Scenarios

### Scenario: PRN with reassessment

- **GIVEN** a PRN oral analgesic last given 8 hours ago
- **WHEN** the @actor:nurse gives it for pain 7/10 and records pain 3/10 at 60 minutes
- **THEN** the dose and its effect are recorded

### Scenario: maximum reached

- **GIVEN** the daily maximum already reached
- **WHEN** another dose is attempted
- **THEN** the message "Maximum daily dose reached; the prescriber must change the order" is shown
