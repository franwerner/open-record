title: Patient account lifecycle
description: An account is open while charges arrive, under review after the 48 h grace period, then billed, and ends paid, in a payment plan, or written off.
components: hospital-backend
---
## Purpose

One account per stay, ED visit or outpatient episode gathers its charges until they are paid or settled.

## States and transitions

- new → open (an episode starts: check-in, ED arrival, admission)
- open → under-review (close-account-on-discharge, 48 hours after the episode ends)
- under-review → open (the @actor:billing-clerk reopens it to add a late charge, with a reason)
- under-review → billed (the @actor:billing-clerk issues the claims and patient balance)
- billed → partly-paid (a payment covers part of the balance)
- billed → paid (the balance is fully paid)
- partly-paid → paid (the rest is paid)
- billed → payment-plan (a payment plan is signed)
- partly-paid → payment-plan (a payment plan is signed)
- payment-plan → paid (the last instalment is paid)
- billed → written-off (a write-off is approved)
- partly-paid → written-off (a write-off is approved)
- payment-plan → written-off (a write-off is approved)

## Scenarios

### Scenario: discharge to paid

- **GIVEN** an open stay account
- **WHEN** the patient is discharged, 48 hours pass, it is billed and paid
- **THEN** it passes under-review, billed and paid

### Scenario: no charges after review

- **GIVEN** an account under review
- **WHEN** a new charge event arrives
- **THEN** it is held for the @actor:billing-clerk, and the account stays under review
