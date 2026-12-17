title: Record left against medical advice
description: A physician records that an assessed patient left against medical advice, with the patient's signed refusal when obtainable.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

A patient who leaves after a physician has started their care is leaving against medical advice; the record must show they were informed. A @actor:physician or @actor:resident-physician records it.

## Main flow

1. The @actor:physician records, on an in-assessment or observation visit, that the patient is leaving against advice, the risks explained and the patient's signed refusal.
2. The visit closes as left-against-advice, the box goes to cleaning and `ed-visit-closed` is published with that outcome.

## Branches

- **[1] the patient leaves without signing**: the @actor:physician records that the refusal could not be signed, and why.

## Errors facing the actor

- No signed refusal and no reason for its absence: "Attach the signed refusal or explain why there is none". The visit stays open.

## Scenarios

### Scenario: signed refusal

- **GIVEN** an in-assessment patient who wants to leave
- **WHEN** the @actor:physician records the risks explained and the signed refusal
- **THEN** the visit is closed as left-against-advice

### Scenario: left without signing

- **GIVEN** a patient who walked out during observation
- **WHEN** the @actor:physician records that no refusal could be signed, and why
- **THEN** the visit is closed as left-against-advice

### Scenario: nothing recorded

- **GIVEN** an in-assessment patient
- **WHEN** the @actor:physician closes as left-against-advice with no refusal and no reason
- **THEN** the message "Attach the signed refusal or explain why there is none" is shown
