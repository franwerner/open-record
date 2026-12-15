title: Collect a payment
description: The cashier takes a payment (cash, debit, credit card or transfer) against a balance, copayment or elective deposit, and a boleta is issued.
components: hospital-backend staff-web
initiated-by: cashier
---
## Purpose

Every peso received is recorded against what it pays and produces a boleta. Done by the @actor:cashier.

## Main flow

1. The @actor:cashier opens the patient's balance, copayment or elective deposit.
2. They record the amount and method: cash, debit card, credit card or bank transfer.
3. The payment is applied and a boleta is issued through the @actor:dte-provider; it is printed or emailed to the patient.

## Branches

- **[1] an elective deposit**: the amount follows elective-deposits-and-payment-plans; it is applied to the account when the episode is billed.

## Errors facing the actor

- An emergency episode deposit: the action is not offered.
- Amount above the balance: "The balance is <amount>". Nothing is recorded.

## Scenarios

### Scenario: copayment

- **GIVEN** a CLP 12,000 copayment
- **WHEN** the @actor:cashier records a debit card payment
- **THEN** it is applied and a boleta is issued

### Scenario: deposit

- **GIVEN** an elective self-pay surgery estimated at CLP 2,000,000
- **WHEN** the @actor:cashier records the deposit
- **THEN** it is held for the episode and a boleta is issued
