title: Clinical record retention
description: Chilean law requires the clinical record to be kept for at least 15 years; patient records are never deleted.
components: patient-registry ehr scheduling emergency inpatient orders pharmacy medication-administration surgery billing incidents staff supplies
---
## Purpose

Chilean law requires the clinical record to be kept for at least 15 years. MediCore meets it by never deleting patient records.

## Rule

- A patient record and its clinical record, including outpatient appointments, referrals, ED visits, inpatient stays, nursing records, orders, specimens, results, imaging reports, medication orders, dispensing records, the libro de control, medication administration records, surgical cases, anesthesia records and the implant register, are kept for at least 15 years, as Chilean law requires; where a law sets a shorter minimum, 15 years still applies.
- Billing records (accounts, charges, claims and payments), patient safety incidents, staff records (profiles, credentials, rotas, on-call rotas and absences, which answer who was on duty during a clinical event) and all supply stock movement history, consumption included, are kept the same 15 years. Card data is never stored at all.
- None of these is ever deleted, including merged and deceased records, cancelled appointments, orders and cases, closed visits, stays and incidents, and superseded versions, so they remain retrievable beyond 15 years.

## Scenarios

### Scenario: old record still retrievable

- **GIVEN** a record created 16 years ago with no activity since
- **WHEN** a @actor:physician looks it up by MRN
- **THEN** the record and its clinical history are returned

### Scenario: deceased record kept

- **GIVEN** a record marked deceased 20 years ago
- **WHEN** it is looked up by MRN
- **THEN** it is returned

### Scenario: no deletion offered

- **GIVEN** any record, in any state
- **WHEN** any user, including the @actor:system-administrator, opens it
- **THEN** no delete action is offered
