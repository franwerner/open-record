title: Specimen lifecycle
description: A specimen is labelled, collected, received by the lab and processed, or rejected.
components: hospital-backend
---
## Purpose

Tracks each physical specimen from label to analysis.

## States and transitions

- new → labelled (collect-specimen prints the label)
- labelled → collected (collect-specimen confirms collection)
- collected → received (receive-specimen accepts it)
- collected → rejected (receive-specimen rejects it, with a reason)
- received → processed (results for its tests are recorded)

## Scenarios

### Scenario: processed

- **GIVEN** a received specimen
- **WHEN** its results are recorded
- **THEN** it is processed

### Scenario: rejected is final

- **GIVEN** a rejected specimen
- **WHEN** someone tries to receive it
- **THEN** it stays rejected; a new specimen is collected
