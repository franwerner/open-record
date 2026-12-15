title: Send lab orders to analyzers
description: When a specimen is received, its tests are sent through the integration engine to the analyzer that runs them, as HL7 messages.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

MediCore is the LIS: it tells each analyzer what to run on each specimen. Recorded as initiated by @actor:clock; the actual trigger is the internal event below.

## Trigger

A specimen accepted by receive-specimen, or an add-on accepted by the lab.

## Main flow

1. Each test of the specimen is routed to the @actor:lab-analyzer configured for it.
2. The order is sent through the integration engine as an HL7 message carrying the specimen barcode, tests and priority.

## Edge cases

- A test with no analyzer connection is not sent; it waits for manual entry.
- The same receipt event delivered twice sends one message.

## Scenarios

### Scenario: sent

- **GIVEN** a received specimen with a CBC
- **WHEN** it is accepted
- **THEN** an HL7 order for the CBC is sent to the hematology @actor:lab-analyzer

### Scenario: manual test

- **GIVEN** a received specimen with a manual test
- **WHEN** it is accepted
- **THEN** nothing is sent for that test and it waits for manual entry
