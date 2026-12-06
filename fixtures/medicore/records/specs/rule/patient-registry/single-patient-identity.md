title: Single patient identity across the network
description: Every person has exactly one MRN across the whole network, issued centrally and never reused.
components: patient-registry
---
## Purpose

A person treated anywhere in the network (4 hospitals and about 20 outpatient clinics) has one patient identity, so their record follows them between sites.

## Rule

- Patient-registry issues one MRN per person for the whole network, centrally, at registration. No hospital or clinic issues or keeps its own patient numbers.
- An MRN is never reused or reassigned, including after a merge or a death.
- Every other module refers to a patient only by MRN.
- No two records that are not merged away may carry the same national ID, or the same passport number plus issuing country. A registration that would create such a record is refused; the existing record is shown and the user is offered to open it.

## Scenarios

### Scenario: same person at another site

- **GIVEN** a person registered at one hospital with MRN X
- **WHEN** they arrive at a clinic in the network
- **THEN** a search by national ID returns MRN X and no new MRN is issued

### Scenario: duplicate national ID refused

- **GIVEN** a record with national ID N exists
- **WHEN** a @actor:receptionist submits a new registration with national ID N
- **THEN** the registration is refused, the existing record is shown and the @actor:receptionist is offered to open it

### Scenario: duplicate passport refused

- **GIVEN** a record with passport P issued by country C exists
- **WHEN** a new registration is submitted with passport P and issuing country C
- **THEN** the registration is refused and the existing record is shown

### Scenario: merged MRN never reused

- **GIVEN** MRN X has been merged into MRN Y
- **WHEN** any new person is registered
- **THEN** the new record is never given MRN X

### Scenario: MRN of a deceased person never reused

- **GIVEN** the person with MRN X has died
- **WHEN** any new person is registered
- **THEN** the new record is never given MRN X
