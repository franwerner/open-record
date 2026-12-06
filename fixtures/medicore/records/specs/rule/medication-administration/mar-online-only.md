title: MAR is online-only on nurse-mobile
description: nurse-mobile never caches administration records offline; doses are recorded only with a live connection, and outages fall to the downtime procedure.
components: medication-administration nurse-mobile
---
## Purpose

An administration recorded offline could be duplicated or contradicted by another nurse; no administration record lives only on a device.

## Rule

- nurse-mobile never stores administration records offline and never synchronises them later.
- A dose can only be recorded as given with a live connection to MediCore.
- When the connection is lost, the @actor:nurse is told the dose was not recorded; during an outage, the downtime procedure applies.

## Scenarios

### Scenario: no connection

- **GIVEN** nurse-mobile without connection
- **WHEN** the @actor:nurse tries to record a dose as given
- **THEN** it is refused with "Not recorded: no connection" and nothing is kept on the device

### Scenario: connection back

- **GIVEN** a refused offline attempt
- **WHEN** the connection returns
- **THEN** nothing is sent automatically; the @actor:nurse records the dose again
