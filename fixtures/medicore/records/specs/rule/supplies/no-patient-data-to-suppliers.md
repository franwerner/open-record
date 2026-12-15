title: No patient data to suppliers
description: Nothing sent to a supplier (usage emails, reports) ever contains patient data; implant usage is reported by UDI only.
components: hospital-backend integration
---
## Purpose

Suppliers need to know what was used, never on whom.

## Rule

- Messages and files to suppliers contain only item, UDI, lot, quantity, site and date.
- They never contain a patient's name, MRN, RUT, diagnosis, or anything that identifies a patient.

## Scenarios

### Scenario: usage email

- **GIVEN** a consignment prosthesis implanted in a patient
- **WHEN** the supplier is emailed
- **THEN** the email lists the UDI, site and date, and nothing about the patient
