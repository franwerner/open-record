---
title: Purge deleted accounts
description: Accounts past their deletion grace period are anonymised for good.
status: accepted
components: [accounts]
initiated-by: [scheduler]
body-hash: be0fe41deedcb8de56518f15056e732f25da6bbcffe149e2745918a71cb1aee1
---

## Purpose

Anonymise for good every account whose 30-day deletion grace period has ended, keeping only what
accounting must keep (decisions/accounts/data-lifecycle/deletion-grace-period.md).

## Trigger

The @actor:scheduler starts the purge job every day at 03:00 UTC.

## Main flow

1. The job selects accounts in `pending_deletion` whose deletion date is today or earlier, 500 at a time.
2. For each account, the job asks payments to delete its saved card tokens at the @actor:payment-provider.
3. In one transaction, the job erases name, phone, address book, password hash, TOTP secret, recovery
   codes, sessions and notification preferences, and replaces the email with
   `deleted-<account id>@invalid`.
4. In the same transaction, the job sets the status to `deleted`, appends the account id to the purge
   log and writes an `AccountAnonymised` event to the outbox.
5. The @actor:event-bus delivers `AccountAnonymised`; cart deletes the account's cart from Redis and
   notifications drops the account's queued messages.
6. The job repeats from step 1 until no account is due, then records how many it anonymised.

## Edge cases

- Orders, payments and store credit entries keep the anonymised account id and are deleted on their
  own schedule (specs/rule/personal-data-retention.md).
- A @actor:payment-provider error at step 2 skips the account; it is tried again the next day, and after 3
  failed days an alert is raised.
- An account whose deletion was cancelled is no longer `pending_deletion` and is not selected.
- Running the job twice in a day anonymises nothing twice: a `deleted` account is never selected.
- A database restore re-applies the anonymisation to every account id in the purge log before the
  database serves traffic.

## Scenarios

### Scenario: due account anonymised

- **GIVEN** an account in `pending_deletion` whose deletion date was yesterday, with 3 orders
- **WHEN** the @actor:scheduler runs the purge
- **THEN** the account is `deleted`, its email is `deleted-<account id>@invalid`, its profile is empty, and the 3 orders still exist linked to it

### Scenario: account still within the grace period

- **GIVEN** an account requested for deletion 29 days ago
- **WHEN** the @actor:scheduler runs the purge
- **THEN** the account is unchanged

### Scenario: provider failure retried

- **GIVEN** a due account whose saved card token the @actor:payment-provider fails to delete
- **WHEN** the @actor:scheduler runs the purge
- **THEN** the account stays `pending_deletion` and is tried again the next day
