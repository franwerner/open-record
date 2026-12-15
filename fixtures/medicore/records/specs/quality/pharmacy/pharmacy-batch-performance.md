title: Cart fill list and libro de control generation time
description: A cart fill list for a 40-bed ward is generated within 30 s, and a site's monthly libro de control within 60 s.
components: hospital-backend
qualifies: specs/flow/pharmacy/dispense-inpatient-medication.md specs/flow/pharmacy/print-libro-de-control.md
---
## Purpose

Daily cart preparation and monthly inspection prints must not stall the pharmacy.

## Scenarios

### Scenario: cart fill list

- **GIVEN** a 40-bed ward with active orders
- **WHEN** the @actor:pharmacy-technician opens its cart fill list
- **THEN** it is generated within 30 s
- **MEASURE** time to generate, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production

### Scenario: libro de control

- **GIVEN** a month of controlled movements at a site
- **WHEN** the @actor:pharmacist produces the libro de control
- **THEN** it is ready within 60 s
- **MEASURE** time to generate, over the load test run
- **VERIFIED-IN** pre-release — nightly k6 load test in staging sized like production
