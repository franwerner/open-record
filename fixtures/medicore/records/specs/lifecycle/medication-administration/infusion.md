title: Infusion lifecycle
description: An IV infusion runs, can be paused and resumed, and is stopped; rate and bag changes are recorded while it runs.
components: medication-administration
---
## Purpose

Continuous infusions are documented by state and rate, by hand in phase 1 (no smart pump integration).

## States and transitions

- new → running (document-infusion: start)
- running → paused (document-infusion: pause)
- paused → running (document-infusion: resume)
- running → stopped (document-infusion: stop)
- paused → stopped (document-infusion: stop)

## Scenarios

### Scenario: start and stop

- **GIVEN** an active infusion order
- **WHEN** the @actor:nurse starts and later stops it
- **THEN** it passes running and stopped

### Scenario: stopped is final

- **GIVEN** a stopped infusion
- **WHEN** the @actor:nurse tries to resume it
- **THEN** it stays stopped; a new infusion is started
