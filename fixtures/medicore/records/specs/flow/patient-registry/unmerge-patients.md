title: Unmerge patients
description: The him-officer reverses a merge within 90 days; the record's merge-time data goes back to it and post-merge data is reassigned item by item.
components: patient-registry staff-web
initiated-by: him-officer
---
## Purpose

A wrong merge mixes two people's histories. The @actor:him-officer reverses it while the separation can still be done reliably.

## Main flow

1. The @actor:him-officer opens a merged record and chooses Unmerge.
2. The record becomes active again, and everything it held at the moment of the merge is re-pointed back to it.
3. Data added to the survivor after the merge is listed; the @actor:him-officer reassigns it item by item, and anything left unassigned stays on the survivor. `patients-unmerged` is published.

## Branches

- **[2] the record was provisional at merge time (merged at identification)**: it returns to provisional instead of active.

## Edge cases

- The limit is 90 days from the merge: day 90 is allowed, day 91 is not.

## Errors facing the actor

- Merge more than 90 days old: "Merges older than 90 days cannot be undone". Nothing changes.

## Scenarios

### Scenario: merge undone

- **GIVEN** record X with a lab order merged into Y 10 days ago
- **WHEN** the @actor:him-officer unmerges X
- **THEN** X is active, the lab order is on X again and `patients-unmerged` is published

### Scenario: post-merge data reassigned

- **GIVEN** a note added to Y after X was merged into it
- **WHEN** the @actor:him-officer unmerges X and reassigns the note to X
- **THEN** the note is on X

### Scenario: post-merge data left on survivor

- **GIVEN** an appointment added to Y after X was merged into it
- **WHEN** the @actor:him-officer unmerges X without reassigning the appointment
- **THEN** the appointment stays on Y

### Scenario: identification merge undone

- **GIVEN** a provisional record merged at identification
- **WHEN** the @actor:him-officer unmerges it
- **THEN** it is provisional again

### Scenario: too old to unmerge

- **GIVEN** a merge done 91 days ago
- **WHEN** the @actor:him-officer chooses Unmerge
- **THEN** the message "Merges older than 90 days cannot be undone" is shown and nothing changes
