title: Search for a patient
description: Staff find a patient by exact identifier or by approximate name and date of birth; billing and bed management see only a reduced result.
components: hospital-backend staff-web
initiated-by: receptionist triage-nurse nurse physician him-officer billing-clerk bed-manager
---
## Purpose

Every staff workflow starts by finding the right patient. Search must find them reliably and never hide that a record was merged, is unverified or is deceased. It is used by the @actor:receptionist, @actor:triage-nurse, @actor:nurse, @actor:physician, @actor:him-officer, @actor:billing-clerk and @actor:bed-manager.

## Main flow

1. The user searches by national ID, by passport number and issuing country, or by MRN, matched exactly; or by family name and date of birth, matched approximately: phonetic and insensitive to accents and case.
2. Results show name, date of birth, sex, MRN and the unverified, national-ID-pending and deceased flags.

## Branches

- **[1] the MRN searched was merged away**: the surviving record is returned, with a notice that the searched MRN was merged into it.
- **[2] the user is a @actor:billing-clerk or @actor:bed-manager**: results show only name, MRN, date of birth and flags.

## Edge cases

- At most 50 results are shown.
- A search by name needs at least 3 characters of the family name.

## Errors facing the actor

- More than 50 matches: "Too many matches, refine your search", and no results are listed.
- Fewer than 3 characters of family name: "Enter at least 3 letters of the family name".
- No match: "No patient found", with a register button for users allowed to register.

## Scenarios

### Scenario: exact search by national ID

- **GIVEN** an active record with national ID N
- **WHEN** a @actor:physician searches for N
- **THEN** that one record is returned with name, date of birth, sex, MRN and flags

### Scenario: approximate name search

- **GIVEN** an active record for "Muñoz", born 1980-05-02
- **WHEN** a @actor:receptionist searches for "Munos" born 1980-05-02
- **THEN** the record is returned

### Scenario: merged MRN resolves to survivor

- **GIVEN** MRN X merged into MRN Y
- **WHEN** a @actor:nurse searches for MRN X
- **THEN** record Y is returned with a notice that X was merged into Y

### Scenario: reduced result for billing

- **GIVEN** an active record
- **WHEN** a @actor:billing-clerk finds it
- **THEN** only name, MRN, date of birth and flags are shown

### Scenario: too many matches

- **GIVEN** 51 records matching a name and date of birth search
- **WHEN** the search runs
- **THEN** the message "Too many matches, refine your search" is shown and no results are listed

### Scenario: name too short

- **GIVEN** a family name search of 2 characters
- **WHEN** it is submitted
- **THEN** the message "Enter at least 3 letters of the family name" is shown

### Scenario: no match

- **GIVEN** no record matches
- **WHEN** a @actor:receptionist searches
- **THEN** "No patient found" is shown with a register button
