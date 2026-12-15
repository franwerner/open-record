title: Register a patient
description: A receptionist registers a citizen or foreigner after a mandatory search; the national ID is checked with the national registry and a network-wide MRN is issued.
components: hospital-backend staff-web
initiated-by: receptionist
---
## Purpose

The @actor:receptionist creates the one patient identity a person will have across the whole network, without creating a duplicate.

## Main flow

1. The @actor:receptionist searches by national ID, or by passport number and issuing country, as search-patient describes. The create form only opens after a search with no match.
2. The @actor:receptionist enters the data minimum-registration-data requires for a citizen or a foreigner.
3. For a citizen, the national ID is checked with @actor:national-health-id.
4. The system checks single-patient-identity, issues the MRN and publishes `patient-registered`.

## Branches

- **[1] the search finds a match**: the existing record opens instead and nothing is created.
- **[2] the RUT check digit does not match the RUT number**: the RUT is refused at input and the national registry is not called.
- **[3] the registry returns a name or date of birth different from what was entered**: the registry values are shown; the @actor:receptionist accepts them, and they are saved, or cancels the registration.
- **[3] the registry does not answer within 10 seconds**: the record is created as unverified and the unverified flag is shown on it.

## Edge cases

- A foreigner registration does not call the national registry.

## Errors facing the actor

- Same national ID, or same passport and issuing country, as an existing record: "A patient with this national ID already exists", with a button to open the existing record. Nothing is created.
- RUT with a wrong check digit: "Invalid RUT: the check digit does not match". Nothing is created.
- Required fields missing: "Required: <list of missing fields>". Nothing is created.

## Scenarios

### Scenario: citizen registered and verified

- **GIVEN** a search by national ID with no match and a complete citizen registration
- **WHEN** the @actor:receptionist submits it and the registry confirms the national ID
- **THEN** a record with a new MRN is created and `patient-registered` is published

### Scenario: search finds the patient

- **GIVEN** an existing record with national ID N
- **WHEN** the @actor:receptionist searches for N
- **THEN** the existing record opens and no create form is offered

### Scenario: invalid RUT check digit

- **GIVEN** a citizen registration with RUT 12.345.678-0, whose correct check digit is 5
- **WHEN** it is submitted
- **THEN** the message "Invalid RUT: the check digit does not match" is shown, the national registry is not called and nothing is created

### Scenario: registry data differs and is accepted

- **GIVEN** a citizen registration whose date of birth differs from the registry
- **WHEN** the @actor:receptionist accepts the registry values
- **THEN** the record is created with the registry date of birth

### Scenario: registry data differs and registration is cancelled

- **GIVEN** a citizen registration whose name differs from the registry
- **WHEN** the @actor:receptionist cancels
- **THEN** no record is created

### Scenario: registry does not answer

- **GIVEN** the registry does not answer within 10 seconds
- **WHEN** a complete citizen registration is submitted
- **THEN** the record is created with the unverified flag shown

### Scenario: foreigner registered without registry call

- **GIVEN** a complete foreigner registration with passport and issuing country
- **WHEN** it is submitted
- **THEN** the record is created and the national registry is not called

### Scenario: duplicate national ID refused

- **GIVEN** an existing record with national ID N
- **WHEN** a registration with national ID N is submitted
- **THEN** the message "A patient with this national ID already exists" is shown with a button to open the existing record, and nothing is created

### Scenario: missing fields refused

- **GIVEN** a citizen registration without date of birth and contact phone
- **WHEN** it is submitted
- **THEN** the message "Required: date of birth, contact phone" is shown and nothing is created
