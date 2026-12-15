title: Load the procedure catalogue
description: The system administrator loads procedure catalogue changes approved by the clinical committee, with each FONASA mapping signed off by the billing manager.
components: hospital-backend staff-web
initiated-by: system-administrator
---
## Purpose

The local procedure catalogue drives surgical requests, operative notes and billing. Its content is a clinical decision; its FONASA mapping is a billing one. The @actor:system-administrator loads it.

## Main flow

1. The @actor:system-administrator loads added or changed catalogue entries, each with its SNOMED CT procedure and FONASA tariff code.
2. They record the clinical committee approval (date, reference) and the billing manager's sign-off of the FONASA mappings.
3. A new catalogue version applies to new requests; existing cases keep the entry they were requested with.

## Errors facing the actor

- No committee approval: "Record the clinical committee approval". Nothing is loaded.
- An entry without FONASA sign-off: "FONASA mapping not signed off for <entry>". That entry is not loaded.

## Scenarios

### Scenario: loaded

- **GIVEN** a committee-approved new procedure with a signed-off FONASA code
- **WHEN** the @actor:system-administrator loads it
- **THEN** surgeons can request it

### Scenario: no FONASA sign-off

- **GIVEN** an entry whose FONASA mapping is not signed off
- **WHEN** the catalogue is loaded
- **THEN** that entry is refused with "FONASA mapping not signed off for <entry>"
