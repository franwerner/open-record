title: Enter a downtime record
description: Within 24 hours of recovery, the author or a ward nurse types in a paper downtime record with its real clinical times; it is marked 'entered from downtime form'.
components: ehr emergency inpatient medication-administration staff-web
initiated-by: nurse physician triage-nurse
---
## Purpose

During an outage, care is recorded on paper (see the core downtime procedure). Those records must reach MediCore with their real clinical times and visibly marked as transcribed. They are typed in by their author, a @actor:physician, @actor:triage-nurse or @actor:nurse, or by a ward @actor:nurse.

## Main flow

1. After MediCore recovers, the author of the paper record, or a ward @actor:nurse, opens the patient and chooses to enter a downtime record of the matching kind (vitals, triage, medication given, note...).
2. They enter the content and the real clinical time written on the form.
3. The record is saved with both its clinical time and its entry time, and marked "entered from downtime form", showing who typed it in.

## Edge cases

- Records are to be entered within 24 hours of recovery. A record entered later is still accepted, flagged "late", and placed in the @actor:him-officer queue for review.
- A downtime record whose clinical time falls before a later record already in MediCore is placed in clinical order, not entry order.

## Errors facing the actor

- No clinical time: "Enter the time written on the downtime form". Nothing is saved.
- Clinical time outside the outage window: "This time is outside the downtime period <start>-<end>". Nothing is saved.

## Scenarios

### Scenario: vitals from downtime form

- **GIVEN** an outage from 02:00 to 04:00 and a paper vitals entry at 03:10
- **WHEN** a @actor:nurse types it in at 05:00
- **THEN** the vitals show at 03:10, marked "entered from downtime form", entered at 05:00 by that @actor:nurse

### Scenario: clinical order kept

- **GIVEN** a downtime triage at 02:30 and an arrival already recorded at 02:20
- **WHEN** the @actor:triage-nurse types in the triage
- **THEN** it appears after the 02:20 arrival in the timeline

### Scenario: missing clinical time

- **GIVEN** a downtime form being typed in by a @actor:physician
- **WHEN** it is saved without clinical time
- **THEN** the message "Enter the time written on the downtime form" is shown and nothing is saved

### Scenario: time outside outage

- **GIVEN** an outage from 02:00 to 04:00
- **WHEN** a downtime record with clinical time 05:30 is entered
- **THEN** the message "This time is outside the downtime period 02:00-04:00" is shown
