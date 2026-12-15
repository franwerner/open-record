title: Imaging order lifecycle
description: An imaging order is placed, performed when the RIS/PACS reports the study, reported (preliminary, then final) and acknowledged; it can be cancelled before it is performed.
components: hospital-backend
---
## Purpose

Defines where an imaging order is. Scheduling of modalities happens in the external RIS/PACS.

## States and transitions

- new → placed (place-order, sent to @actor:pacs)
- placed → performed (@actor:pacs reports the study available)
- performed → preliminary-reported (a @actor:resident-physician signs a preliminary report)
- performed → final-reported (a @actor:radiologist signs a final report)
- preliminary-reported → final-reported (the @actor:radiologist co-signs or replaces the preliminary report)
- final-reported → acknowledged (review-and-acknowledge-results)
- placed → cancelled (cancel-order)

## Scenarios

### Scenario: radiologist reports

- **GIVEN** a performed CT
- **WHEN** the @actor:radiologist signs the report
- **THEN** the order is final-reported

### Scenario: resident preliminary

- **GIVEN** a performed X-ray
- **WHEN** a @actor:resident-physician signs a preliminary report
- **THEN** the order is preliminary-reported until the @actor:radiologist co-signs

### Scenario: cannot cancel after study

- **GIVEN** a performed study
- **WHEN** the ordering @actor:physician tries to cancel it
- **THEN** it stays performed
