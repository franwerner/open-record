---
title: Delete my account
description: A customer asks for their account to be deleted, with a grace period to change their mind.
status: accepted
components: [accounts]
initiated-by: [customer]
body-hash: eca6c55d09b8ce8a6a8a2beea436510b5afe6ea0cebce0d77febc73165392279
---

## Purpose

A @actor:customer asks for their account and personal data to be deleted, and has 30 days to change
their mind before it is anonymised (decisions/accounts/data-lifecycle/deletion-grace-period.md).

## Main flow

1. The @actor:customer opens Privacy in their account settings and chooses "Delete my account".
2. The storefront explains what is erased, what is kept for accounting, that the store credit balance is
   lost, and the date 30 days from now when the deletion takes effect.
3. The @actor:customer confirms with their password, and a TOTP code when two-factor authentication is on.
4. The platform checks the account has no order placed but not yet delivered or cancelled, and no
   return in progress.
5. The platform sets the account to `pending_deletion` with the deletion date, deletes every session,
   and stops marketing messages.
6. The platform queues a confirmation email with the deletion date and how to cancel.
7. The storefront logs the @actor:customer out and shows the deletion date.

## Branches

- **[3] The password or code is wrong** → nothing changes, and the failure counts towards the lock.
- **[4] An order or a return is still open** → refused with "You have an order in progress. You can
  delete your account once it is delivered or cancelled", listing the order numbers.
- **[7] The @actor:customer logs in again before the deletion date** → a page shows the date and a "Keep
  my account" button; choosing it returns the account to its previous status, nothing else is
  available, and a "deletion cancelled" email is sent.

## Edge cases

- During the 30 days the email cannot be used to sign up again, and no order can be placed.
- Saved cards stay with the @actor:payment-provider until the purge removes them.
- After the deletion date, specs/process/purge-deleted-accounts.md anonymises the account; it cannot be
  restored.

## Scenarios

### Scenario: deletion requested

- **GIVEN** an `active` account with only delivered orders
- **WHEN** the @actor:customer confirms deletion with the right password
- **THEN** the account is `pending_deletion` with a date 30 days ahead, all sessions are ended, and a confirmation email is queued

### Scenario: deletion cancelled within the grace period

- **GIVEN** an account requested for deletion 12 days ago
- **WHEN** the @actor:customer logs in and chooses "Keep my account"
- **THEN** the account is `active` again with its orders, addresses and store credit intact

### Scenario: open order blocks deletion

- **GIVEN** an account with an order in `shipped` status
- **WHEN** the @actor:customer asks to delete the account
- **THEN** the request is refused and the account stays `active`
