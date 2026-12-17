title: Export reorder suggestions to the ERP
description: Nightly at 01:00, pharmacy exports reorder suggestions per site as CSV over SFTP to the network's ERP, where purchase orders are made.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Purchasing happens in the @actor:erp, outside MediCore; MediCore tells it what is needed. Triggered by @actor:clock.

## Trigger

Nightly at 01:00.

## Main flow

1. For each pharmacy site, drugs below their reorder point are listed with suggested quantities.
2. The list is sent as a CSV file over SFTP to the @actor:erp through the integration engine.

## Edge cases

- A failed export is alerted and retried on the next run.

## Scenarios

### Scenario: exported

- **GIVEN** 12 drugs below reorder point at a site
- **WHEN** the job runs at 01:00
- **THEN** a CSV with 12 suggestions for that site reaches the @actor:erp

### Scenario: failure

- **GIVEN** the @actor:erp SFTP server unreachable
- **WHEN** the export fails
- **THEN** it is alerted and retried the next night
