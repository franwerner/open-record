title: Report consignment usage
description: Each implanted consignment item is emailed the same day to the supplier's contact (UDI only, no patient data) and included in the nightly usage file to the ERP.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Suppliers replace and invoice what was used; the ERP raises the replacement purchase order and matches the invoice. Triggered by @actor:clock and by implant use.

## Trigger

A consignment item becoming implanted; and nightly for the ERP file.

## Main flow

1. The same day, an email goes to the supplier's contact with the used UDI, site and date, and no patient data.
2. Nightly, a usage file with every implanted consignment item is sent to the @actor:erp over SFTP.

## Scenarios

### Scenario: email

- **GIVEN** a prosthesis implanted at 10:00
- **WHEN** the email is sent
- **THEN** the supplier gets the UDI, site and date, and nothing about the patient

### Scenario: ERP file

- **GIVEN** 3 consignment items implanted today
- **WHEN** the nightly file runs
- **THEN** the @actor:erp receives the 3
