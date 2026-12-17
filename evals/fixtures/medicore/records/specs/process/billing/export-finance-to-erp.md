title: Export finance data to the ERP
description: Nightly, a daily journal summary per site and account and the receivables per payer are sent to the ERP as CSV over SFTP.
components: hospital-backend integration
initiated-by: clock
---
## Purpose

Accounting lives in the @actor:erp. MediCore sends it what it needs. Triggered by @actor:clock.

## Trigger

Nightly, by the same route as the pharmacy reorder export.

## Main flow

1. The day's journal summary per site and accounting account is produced.
2. Receivables per payer are produced.
3. Both are sent as CSV files over SFTP to the @actor:erp through the integration engine.

## Edge cases

- A failed export is alerted and retried on the next run, covering every day not yet exported.

## Scenarios

### Scenario: exported

- **GIVEN** a day of payments and billing at 4 sites
- **WHEN** the nightly export runs
- **THEN** the @actor:erp receives the journal summary per site and account and the receivables per payer

### Scenario: catch-up

- **GIVEN** last night's export failed
- **WHEN** tonight's export runs
- **THEN** it covers both days
