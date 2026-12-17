title: Request a surgery
description: A surgeon or resident requests a case from the local procedure catalogue (mapped to SNOMED CT and FONASA codes), with laterality, duration, urgency, anesthesia type, equipment, implants and ICU need.
components: hospital-backend staff-web
initiated-by: surgeon resident-physician
---
## Purpose

Every case starts with a request carrying what the OR needs to plan it. Made by the @actor:surgeon or a surgical @actor:resident-physician.

## Main flow

1. The requester chooses the procedure from the local procedure catalogue; each entry maps to a SNOMED CT procedure and a FONASA tariff code.
2. They enter laterality where applicable, estimated duration, urgency category, requested anesthesia type, special equipment and implants, and whether an ICU bed is needed afterwards.
3. The case is requested and appears in the @actor:or-scheduler queue by urgency.

## Errors facing the actor

- Laterality missing for a procedure that has one: "Choose the side". Nothing is requested.
- Urgency or duration missing: "Required: <list of missing fields>". Nothing is requested.

## Scenarios

### Scenario: elective request

- **GIVEN** a patient needing a left knee replacement
- **WHEN** the @actor:surgeon requests it, elective, 120 minutes, spinal anesthesia, implant, no ICU
- **THEN** the case is requested and in the @actor:or-scheduler queue

### Scenario: laterality missing

- **GIVEN** a hernia repair from the catalogue
- **WHEN** it is requested without side
- **THEN** the message "Choose the side" is shown
