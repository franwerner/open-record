title: Place an order
description: A physician or resident orders lab or imaging tests from an encounter, with priority and clinical indication; duplicate warnings, imaging safety checks and the allergy rule apply.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Every test starts with an order from a @actor:physician or @actor:resident-physician, tied to an encounter so the result returns to the right context.

## Main flow

1. The clinician opens an open encounter and chooses lab or imaging tests.
2. For each test they set the priority (routine, urgent or STAT) and the clinical indication.
3. duplicate-order-warning is checked; for imaging, the applicable imaging-safety-checks are answered.
4. The order is placed and `order-placed` is published. Lab orders appear for specimen collection; imaging orders are sent to @actor:pacs.

## Errors facing the actor

- No clinical indication: "Required: clinical indication". Nothing is placed.
- Imaging safety check unanswered: "Answer the safety checks". Nothing is placed.
- No open encounter: "Open an encounter to place orders". Nothing is placed.

## Scenarios

### Scenario: lab order

- **GIVEN** an open ED encounter
- **WHEN** a @actor:physician orders a CBC and electrolytes, STAT, with an indication
- **THEN** the order is placed and appears for collection

### Scenario: imaging order

- **GIVEN** an open inpatient encounter
- **WHEN** a @actor:resident-physician orders a contrast CT and answers allergy and eGFR checks
- **THEN** the order is placed and sent to @actor:pacs

### Scenario: indication missing

- **GIVEN** an open encounter
- **WHEN** a test is ordered without indication
- **THEN** the message "Required: clinical indication" is shown
