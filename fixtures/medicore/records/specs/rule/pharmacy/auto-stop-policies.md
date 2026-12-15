title: Auto-stop and review policies
description: Antibiotics stop at 7 days unless renewed (flag on day 6); IV opioids need review at 72 h (flag only); restricted antimicrobials need infectious-disease approval within 48 h or the pharmacist puts them on hold.
components: hospital-backend
---
## Purpose

Some therapies are continued by default when they should be re-decided.

## Rule

| Drug class | Policy |
|---|---|
| Antibiotics | flagged to the prescriber on day 6; stopped automatically at 7 days unless renewed |
| IV opioids | flagged for review at 72 hours; not stopped |
| Restricted antimicrobials: carbapenems, vancomycin, linezolid, colistin | need infectious-disease approval within 48 hours; otherwise the @actor:pharmacist puts the order on hold |

## Scenarios

### Scenario: antibiotic flagged

- **GIVEN** an antibiotic started 6 days ago
- **WHEN** day 6 begins
- **THEN** the prescriber is flagged to renew or stop it

### Scenario: antibiotic stopped

- **GIVEN** an antibiotic started 7 days ago and not renewed
- **WHEN** 7 days pass
- **THEN** the order is discontinued

### Scenario: opioid review

- **GIVEN** an IV morphine order started 72 hours ago
- **WHEN** the time passes
- **THEN** it is flagged for review and stays active

### Scenario: restricted antimicrobial

- **GIVEN** a meropenem order started 48 hours ago without infectious-disease approval
- **WHEN** the time passes
- **THEN** the @actor:pharmacist is prompted to put it on hold
