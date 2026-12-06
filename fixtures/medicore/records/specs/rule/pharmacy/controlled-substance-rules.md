title: Controlled substance rules
description: Estupefacientes and psicotrópicos are tracked in an electronic libro de control; ward stock is counted at every shift change by two nurses, the vault daily by a pharmacist and a technician; every waste is witnessed; a discrepancy blocks the next count until the head of pharmacy closes it.
components: pharmacy medication-administration
---
## Purpose

Controlled drugs are regulated by the health authority (ISP/SEREMI) and diverted if not tracked strictly.

## Rule

- Every movement of an estupefaciente or psicotrópico (receipt, transfer, dispensing, administration, return, waste) is recorded in the electronic libro de control in MediCore.
- Ward controlled-drug stock is counted at every shift change by the outgoing and incoming @actor:nurse together; both sign.
- The pharmacy vault is counted daily by a @actor:pharmacist and a @actor:pharmacy-technician; both sign.
- Every waste is witnessed by a second @actor:nurse or a @actor:pharmacist; both sign.
- A count discrepancy blocks the sign-off of the next count of that location until the head of pharmacy (a @actor:pharmacist role) closes it with a reason.
- A receta cheque is on the official paper form, signed by hand; MediCore records its folio number.

## Scenarios

### Scenario: shift count

- **GIVEN** ward morphine stock
- **WHEN** the outgoing and incoming @actor:nurse count it together and both sign
- **THEN** the count is recorded

### Scenario: waste needs witness

- **GIVEN** a partly used morphine ampoule
- **WHEN** a @actor:nurse records the waste without a witness
- **THEN** the waste is not recorded

### Scenario: discrepancy blocks

- **GIVEN** a ward count with one ampoule missing
- **WHEN** the next shift tries to sign their count
- **THEN** the sign-off is blocked until the head of pharmacy closes the discrepancy
