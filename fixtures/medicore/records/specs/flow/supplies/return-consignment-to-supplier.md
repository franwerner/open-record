title: Return consignment to the supplier
description: A warehouse clerk returns unused, expiring or recalled consignment implants to their supplier.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Consignment the hospital will not use goes back. Done by the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk selects consignment items by UDI and records the return reference.
2. They are returned and leave consignment tracking.

## Scenarios

### Scenario: returned

- **GIVEN** 2 prostheses expiring next month
- **WHEN** the @actor:warehouse-clerk returns them
- **THEN** they are returned

### Scenario: implanted not returnable

- **GIVEN** an implanted UDI
- **WHEN** a return is attempted
- **THEN** it is refused
