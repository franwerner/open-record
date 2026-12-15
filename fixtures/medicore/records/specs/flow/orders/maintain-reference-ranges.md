title: Maintain reference ranges and critical limits
description: A lab technician changes a test's reference ranges or critical limits; the change takes effect only after a lab supervisor approves it, as a new audited version.
components: hospital-backend staff-web
initiated-by: lab-technician
---
## Purpose

Ranges change with reagents and methods. The lab owns them; every change is approved and versioned so each result can show the range it was judged against.

## Main flow

1. A @actor:lab-technician edits a test's reference ranges by age and sex, or its critical limits, with the reason.
2. A lab supervisor (a @actor:lab-technician in the supervisor role) approves the change.
3. A new range version takes effect from that moment; earlier results keep the version they used. The change is audited with proposer, approver and times.

## Branches

- **[2] the supervisor rejects it**: nothing changes and the proposer sees the reason.

## Errors facing the actor

- Overlapping age bands for the same sex: "Age bands overlap: <bands>". Nothing is proposed.

## Scenarios

### Scenario: approved change

- **GIVEN** a potassium range version 3 in use
- **WHEN** a @actor:lab-technician proposes a new adult range and a supervisor approves it
- **THEN** new results use version 4 and earlier results still show version 3

### Scenario: rejected

- **GIVEN** a proposed change
- **WHEN** the supervisor rejects it with a reason
- **THEN** version 3 stays in use and the proposer sees the reason

### Scenario: overlapping bands

- **GIVEN** a proposal with bands 0-12 and 10-18 years for the same sex
- **WHEN** it is submitted
- **THEN** the message "Age bands overlap: 0-12, 10-18" is shown
