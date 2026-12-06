title: Minimum registration data
description: The data required to create a patient record, by kind of registration: citizen, foreigner, newborn or unidentified.
components: patient-registry
---
## Purpose

A record is only created when there is enough data to find the person again and tell them apart from others. What counts as enough depends on who is being registered.

## Rule

| Kind | Required identifier | Other required data |
|---|---|---|
| Citizen | national ID | family name, given name, date of birth, sex, one contact phone |
| Foreigner | passport number + issuing country | family name, given name, date of birth, sex, one contact phone |
| Newborn | none until the national ID is issued; linked to the mother's MRN | date of birth, time of birth, sex, mother's MRN; name optional, defaulting to "Newborn of <mother family name>" |
| Unidentified | none | temporary name, sex, estimated age, registering site, arrival time |

- A registration missing any required field of its kind is refused, and the missing fields are named.
- A citizen whose national ID cannot be checked because the national registry is unavailable is registered as *unverified*. The unverified flag stays visible on the record until the ID is verified.

## Scenarios

### Scenario: citizen registered

- **GIVEN** a national ID, family name, given name, date of birth, sex and a contact phone
- **WHEN** a citizen registration is submitted
- **THEN** the record is created

### Scenario: citizen without national ID refused

- **GIVEN** a citizen registration with every field except the national ID
- **WHEN** it is submitted
- **THEN** it is refused and the national ID is named as missing

### Scenario: citizen without contact phone refused

- **GIVEN** a citizen registration with every field except a contact phone
- **WHEN** it is submitted
- **THEN** it is refused and the contact phone is named as missing

### Scenario: foreigner registered with passport

- **GIVEN** a passport number, issuing country, family name, given name, date of birth, sex and a contact phone
- **WHEN** a foreigner registration is submitted
- **THEN** the record is created without a national ID

### Scenario: foreigner without issuing country refused

- **GIVEN** a foreigner registration with a passport number but no issuing country
- **WHEN** it is submitted
- **THEN** it is refused and the issuing country is named as missing

### Scenario: newborn registered without name

- **GIVEN** a date of birth, time of birth, sex and the mother's MRN, with no name, and the mother's family name is Pérez
- **WHEN** a newborn registration is submitted
- **THEN** the record is created with the name "Newborn of Pérez", no national ID, and a link to the mother's MRN

### Scenario: newborn without mother refused

- **GIVEN** a newborn registration with no mother's MRN
- **WHEN** it is submitted
- **THEN** it is refused and the mother's MRN is named as missing

### Scenario: unidentified patient registered

- **GIVEN** a temporary name, sex, estimated age, registering site and arrival time
- **WHEN** an unidentified registration is submitted
- **THEN** the record is created with no identifier

### Scenario: registry down at citizen registration

- **GIVEN** the national registry is unavailable
- **WHEN** a complete citizen registration is submitted
- **THEN** the record is created and shows the unverified flag
