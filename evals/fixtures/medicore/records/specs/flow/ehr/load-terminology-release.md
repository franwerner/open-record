title: Load a terminology release
description: The system administrator loads a new SNOMED CT or ICD-10 release only after a recorded clinical-informatics sign-off; never automatically.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

A new terminology release changes what clinicians can choose. It is reviewed before it reaches them.

## Main flow

1. The @actor:system-administrator uploads a SNOMED CT or ICD-10 release and records the clinical-informatics sign-off: who signed and when.
2. The release is loaded and becomes the current one; the previous release is kept so existing codes stay readable.

## Errors facing the actor

- No sign-off recorded: "Record the clinical-informatics sign-off". Nothing is loaded.

## Scenarios

### Scenario: release loaded

- **GIVEN** a new SNOMED CT release with a recorded sign-off
- **WHEN** the @actor:system-administrator loads it
- **THEN** it is the current release and the previous one is kept

### Scenario: no sign-off

- **GIVEN** a new ICD-10 release
- **WHEN** the @actor:system-administrator loads it without sign-off
- **THEN** the message "Record the clinical-informatics sign-off" is shown and nothing is loaded
