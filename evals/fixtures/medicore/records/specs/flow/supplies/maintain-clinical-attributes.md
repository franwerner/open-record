title: Maintain clinical attributes of supply items
description: MediCore's own attributes of each ERP item are maintained: chargeable, implant, sterile, latex.
components: hospital-backend staff-web
initiated-by: warehouse-clerk billing-clerk
---
## Purpose

The ERP knows what an item is commercially; MediCore needs to know what it means clinically. Maintained by the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk opens an item from the ERP item master and sets implant, sterile and latex.
2. The billing manager (a @actor:billing-clerk role) sets whether the item is chargeable.

## Edge cases

- An item marked chargeable without a price in billing's price lists is flagged to the billing manager.

## Scenarios

### Scenario: implant

- **GIVEN** a new prosthesis from the ERP item master
- **WHEN** it is marked implant and chargeable
- **THEN** it is consumed only by UDI scan against a patient

### Scenario: no price

- **GIVEN** an item marked chargeable
- **WHEN** billing has no price for it
- **THEN** the billing manager is flagged
