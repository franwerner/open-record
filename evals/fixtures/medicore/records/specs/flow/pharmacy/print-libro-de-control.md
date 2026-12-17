title: Print the libro de control
description: A pharmacist prints the monthly libro de control of estupefacientes and psicotrópicos for health authority inspection.
components: hospital-backend staff-web
initiated-by: pharmacist
---
## Purpose

The health authority (ISP/SEREMI) inspects the libro de control on paper. MediCore keeps it electronically; the @actor:pharmacist prints it monthly.

## Main flow

1. The @actor:pharmacist chooses a pharmacy site and a month.
2. The libro de control for that month is produced: every movement of every estupefaciente and psicotrópico, with running balances, signatures and receta cheque folios.
3. It is printed; the printing is audited.

## Scenarios

### Scenario: monthly print

- **GIVEN** a closed month with controlled movements
- **WHEN** the @actor:pharmacist prints its libro de control
- **THEN** every movement, balance and signature of the month is on it

### Scenario: running balance

- **GIVEN** an opening balance of 50 and 20 movements in the month
- **WHEN** the book is printed
- **THEN** each line shows the balance after that movement
