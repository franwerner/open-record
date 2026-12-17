title: Dispense inpatient medication in unit-dose carts
description: Pharmacy technicians fill 24-hour unit-dose carts per patient for general wards, delivered daily at 14:00 with top-up runs for new orders; a pharmacist checks every cart before it leaves.
components: hospital-backend staff-web
initiated-by: pharmacy-technician pharmacist
---
## Purpose

General wards receive each patient's doses for the next 24 hours, prepared and checked in the pharmacy.

## Main flow

1. The @actor:pharmacy-technician opens the cart fill list for a ward: active verified orders, doses for the next 24 hours per patient.
2. They fill each patient drawer with unit doses, scanning each product; lot and expiry are recorded.
3. A @actor:pharmacist checks the cart and signs it; only then can it leave the pharmacy.
4. Carts are delivered daily at 14:00; stock moves from the pharmacy to the ward cart.

## Branches

- **[1] a new or changed order after the daily fill**: it goes on the next top-up run, filled and checked the same way.

## Errors facing the actor

- Scanned product does not match the order: "Wrong product for this order". It is not added.
- Expired or quarantined lot: "This lot cannot be dispensed". It is not added.
- Cart leaving without pharmacist check: "A pharmacist must check this cart". It is not released.

## Scenarios

### Scenario: cart filled and checked

- **GIVEN** a ward with 20 patients and active orders
- **WHEN** the @actor:pharmacy-technician fills the cart and the @actor:pharmacist checks it
- **THEN** the cart is released for the 14:00 delivery

### Scenario: wrong product

- **GIVEN** an order for 500 mg tablets
- **WHEN** a 250 mg product is scanned
- **THEN** the message "Wrong product for this order" is shown

### Scenario: top-up

- **GIVEN** an order verified at 16:00
- **WHEN** the next top-up run is prepared
- **THEN** it includes that order's doses
