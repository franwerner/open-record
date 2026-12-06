title: Pharmacist verification before the first dose
description: Every order is verified by a pharmacist before the first dose, except STAT orders and orders written in the ED, ICU or operating rooms, which can be given from ward stock under emergency override and must be verified within 60 minutes.
components: pharmacy medication-administration
---
## Purpose

A second professional check before the first dose catches errors the prescriber missed, without delaying emergencies.

## Rule

- Every medication order is verified by a @actor:pharmacist before the first dose is dispensed or given.
- Exception: STAT orders, and orders written in the ED, ICU or operating rooms. A @actor:nurse can give the first dose from ward stock under the emergency override; a @actor:pharmacist must verify the order within 60 minutes afterwards.
- A @actor:pharmacy-technician can never verify an order.
- A @actor:pharmacist is on duty 24/7 in each of the 4 hospitals. Clinics have no inpatient pharmacy.

## Scenarios

### Scenario: routine waits

- **GIVEN** a routine order on a general ward, not verified
- **WHEN** the @actor:nurse tries to give the first dose
- **THEN** it cannot be given

### Scenario: STAT override

- **GIVEN** a STAT order not yet verified
- **WHEN** the @actor:nurse gives the first dose from ward stock under emergency override
- **THEN** the dose is recorded and verification is due within 60 minutes

### Scenario: ICU override

- **GIVEN** a routine order written in ICU
- **WHEN** the @actor:nurse gives the first dose from ward stock
- **THEN** it is allowed under emergency override

### Scenario: technician cannot verify

- **GIVEN** a pending order
- **WHEN** a @actor:pharmacy-technician opens it
- **THEN** no verify action is offered
