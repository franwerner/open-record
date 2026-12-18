title: Refund part of a payment
description: A customer gets part of a captured payment back; the refund cannot exceed what is left to refund.
components: shop
initiated-by: customer
---
## Purpose

A @actor:customer who returns part of an order gets that part of their money back.

## Main flow

1. The @actor:customer asks for a refund of part of a captured payment.
2. The system checks the amount against what is left to refund.
3. The system returns the money through the payment provider and confirms it.

## Scenarios

### Scenario: Partial refund

- **GIVEN** a captured payment of 100.00 with nothing refunded
- **WHEN** the @actor:customer asks for 30.00 back
- **THEN** 30.00 is refunded and 70.00 remains refundable

### Scenario: Refund above what is left

- **GIVEN** a captured payment of 100.00 with 80.00 already refunded
- **WHEN** the @actor:customer asks for 30.00 back
- **THEN** the refund is rejected and nothing is returned
