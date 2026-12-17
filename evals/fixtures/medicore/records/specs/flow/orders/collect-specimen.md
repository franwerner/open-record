title: Collect a specimen
description: A nurse (wards, ED) or phlebotomist (outpatients) prints barcoded labels, confirms the patient, and records the collection time on nurse-mobile or staff-web.
components: hospital-backend nurse-mobile staff-web
initiated-by: nurse phlebotomist
---
## Purpose

Most lab errors happen before analysis: wrong patient, wrong tube, unknown time. The collector proves the match. A @actor:nurse collects on wards and in the ED; a @actor:phlebotomist collects from outpatients.

## Main flow

1. The collector opens the patient's pending lab orders and prints one barcoded label per specimen, showing patient, tests, tube and priority.
2. They scan the patient's wristband and each label after labelling the tube.
3. They confirm collection; the collection time and collector are recorded and the order becomes collected.

## Branches

- **[2] an outpatient without a wristband**: the @actor:phlebotomist confirms full name and date of birth with the patient, then scans each label.

## Errors facing the actor

- Wristband and label belong to different patients: "Label does not match this patient". Nothing is recorded.

## Scenarios

### Scenario: ward collection

- **GIVEN** an inpatient with a pending CBC
- **WHEN** the @actor:nurse prints the label, scans the wristband and label, and confirms
- **THEN** the order is collected with time and collector

### Scenario: outpatient

- **GIVEN** an outpatient with pending lab orders
- **WHEN** the @actor:phlebotomist confirms name and date of birth and scans the labels
- **THEN** the order is collected

### Scenario: mismatch

- **GIVEN** a label for another patient
- **WHEN** the @actor:nurse scans it after the wristband
- **THEN** the message "Label does not match this patient" is shown and nothing is recorded
