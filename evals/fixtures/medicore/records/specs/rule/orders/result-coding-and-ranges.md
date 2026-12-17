title: Result coding and reference ranges
description: Lab results are coded in LOINC and compared with reference ranges by age and sex; each value is flagged high, low or critical against the lab's limits.
components: hospital-backend
---
## Purpose

A result is only interpretable with its code and its range, and only safe with its flags.

## Rule

- Every lab result is coded in LOINC.
- Each numeric value is compared with the reference range for the patient's age and sex, as configured by the lab per test, and flagged:
  - H above the range, L below it;
  - critical when beyond the critical limits the lab defines for that test.
- A result without a LOINC code cannot be released.

## Scenarios

### Scenario: high value

- **GIVEN** a potassium reference range of 3.5-5.1 mmol/L for an adult
- **WHEN** a result of 5.6 mmol/L is recorded
- **THEN** it is flagged H

### Scenario: critical value

- **GIVEN** a critical upper limit of 6.5 mmol/L for potassium
- **WHEN** a result of 6.8 mmol/L is recorded
- **THEN** it is flagged critical

### Scenario: range by age

- **GIVEN** different hemoglobin ranges for children and adults
- **WHEN** a result is recorded for a 6-year-old
- **THEN** the child range is used

### Scenario: no LOINC

- **GIVEN** a result without LOINC code
- **WHEN** a @actor:lab-technician tries to release it
- **THEN** release is refused
