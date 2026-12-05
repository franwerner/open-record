---
title: Rotate encryption keys
description: Data encryption keys are rotated on a schedule and old data is re-encrypted in the background.
status: accepted
components: [platform]
initiated-by: [scheduler]
body-hash: f573f4141355f6fe20b56ccc9c450fa0a4b30c0225059a434091f1a8f8b44077
---

## Purpose

Personal data stored encrypted, such as addresses, phone numbers and webhook secrets, is moved to a
fresh data encryption key regularly, so one leaked key exposes a bounded amount of data.

## Trigger

@actor:scheduler starts the rotation on the first day of every quarter at 04:00 UTC; an engineer can
also start it at once after a suspected leak.

## Main flow

1. The job generates a new data encryption key and has the vault wrap it with the key-encryption key.
2. It stores the wrapped key as the current key; from then on every new write is encrypted with it.
3. It enqueues re-encryption jobs over every encrypted column, in batches of 1,000 rows ordered by
   primary key.
4. Each batch decrypts its rows with the key they name and re-encrypts them with the current one, in
   one transaction.
5. When no row refers to the previous key any more, the job marks that key `retired`.
6. A retired key is deleted from storage after 30 days, once no backup still needs it.

## Edge cases

- A row written during re-encryption already uses the current key and is skipped.
- A batch that fails is retried up to 5 times; the rotation does not finish while any batch is
  failing, and the old key stays usable.
- Re-encryption pauses when database load is above 70% CPU and resumes when it falls.
- Two rotations never overlap: a new one waits until the previous key is retired.

## Scenarios

### Scenario: quarterly rotation completes

- **GIVEN** 1.2 million encrypted rows under key 7
- **WHEN** the quarterly rotation runs
- **THEN** every row is encrypted under key 8 and key 7 is `retired`

### Scenario: reads during rotation

- **GIVEN** a rotation halfway through
- **WHEN** an order address encrypted under the old key is read
- **THEN** it is decrypted with the old key and returned unchanged

### Scenario: failed batch keeps the old key

- **GIVEN** a batch that fails 5 times
- **WHEN** the rotation checks for remaining rows
- **THEN** the old key is not retired and the on-call engineer is alerted
