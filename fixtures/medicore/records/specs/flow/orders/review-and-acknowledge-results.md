title: Review and acknowledge results
description: A physician or resident reviews released lab results and final imaging reports in a results inbox with flags and trends, and acknowledges each.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

A result nobody reads can harm. Acknowledging says a clinician has seen it. Done by the @actor:physician or @actor:resident-physician.

## Main flow

1. The clinician opens their results inbox: released results and final imaging reports for the orders they placed or the encounters they are responsible for, critical and abnormal first.
2. They open a result, with its flags, previous values and trend.
3. They acknowledge it, optionally with a comment.

## Scenarios

### Scenario: acknowledged

- **GIVEN** a released abnormal hemoglobin in the inbox
- **WHEN** the @actor:physician acknowledges it
- **THEN** it leaves the inbox and shows acknowledged with who and when

### Scenario: corrected result returns

- **GIVEN** an acknowledged result later corrected
- **WHEN** the @actor:physician opens the inbox
- **THEN** the corrected result is there again
