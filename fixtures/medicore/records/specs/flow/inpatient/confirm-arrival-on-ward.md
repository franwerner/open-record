title: Confirm arrival on the ward
description: The receiving nurse confirms the patient is in the assigned bed; the bed becomes occupied, the request fulfilled, and for ED admissions the ED visit closes as admitted.
components: inpatient emergency staff-web nurse-mobile
initiated-by: nurse
---
## Purpose

A patient is only on the ward when a @actor:nurse there says so. That moment also releases the ED.

## Main flow

1. The receiving @actor:nurse confirms the patient is in the assigned bed.
2. The bed becomes occupied, the admission request becomes fulfilled, and `patient-arrived-on-ward` is published.
3. For an ED admission, the ED visit closes as admitted.

## Branches

- **[1] a ward transfer**: the previous bed becomes dirty and a cleaning request is sent.

## Errors facing the actor

- Patient not assigned to this bed: "This patient is assigned to <ward> <bed>". Nothing changes.

## Scenarios

### Scenario: ED patient arrives

- **GIVEN** an ED patient assigned to 3B-12
- **WHEN** the ward @actor:nurse confirms arrival
- **THEN** 3B-12 is occupied, the request is fulfilled and the ED visit is admitted

### Scenario: ward transfer arrives

- **GIVEN** a patient moving from 3B-12 to 4A-02
- **WHEN** the @actor:nurse on 4A confirms arrival
- **THEN** 4A-02 is occupied and 3B-12 is dirty with a cleaning request

### Scenario: wrong bed

- **GIVEN** a patient assigned to 3B-12
- **WHEN** a @actor:nurse confirms them in 3B-14
- **THEN** the message "This patient is assigned to 3B 12" is shown
