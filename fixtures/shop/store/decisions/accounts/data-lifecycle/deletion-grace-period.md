---
title: Account deletion waits 30 days
description: A deleted account is kept for 30 days in case the customer changes their mind, then anonymised.
status: accepted
serves: [specs/flow/delete-my-account.md, specs/process/purge-deleted-accounts.md, specs/lifecycle/account-status.md]
body-hash: e53a126b21af49cfbaada6e55da0cbe555d1b3f1ce44c06e992c7c1d890d2357
---

## Context

An @actor:customer may ask for their account to be deleted, and data protection law requires the
store to erase their personal data without undue delay. Deletion requests are sometimes made in anger
after a bad delivery, or by someone else who got into the account, and about one in eight is followed
by the same person asking to have the account back. Once anonymised, nothing can be restored. At the
same time orders must be kept seven years for accounting (orders/data-lifecycle/orders-kept-seven-years),
so "deleted" cannot mean every row disappears.

## Decision

A deletion request puts the account in `pending_deletion` for **30 days**, then it is **anonymised**:

- The request needs the password, and a second-factor code when it is enabled. It is refused while the
  account has an order that is placed but not yet delivered or cancelled, or a return in progress.
- On request: all sessions are deleted, marketing messages stop, and a confirmation email states the
  date the deletion takes effect and how to cancel it.
- During the 30 days the account cannot buy. Logging in is allowed only to cancel the deletion, which
  puts the account back in the status it had before.
- On day 30 the purge job (specs/process/purge-deleted-accounts.md) anonymises it: profile, address
  book, password hash, second factor, saved card tokens, preferences and sessions are erased; the email
  is replaced by `deleted-<account id>@invalid`; the status becomes `deleted`.
- Orders, payments and store credit entries stay for their own retention period, linked to the
  anonymised account and no longer to any person who can log in. The order keeps its address copy,
  because the invoice needs it.
- Database backups still hold the old data for up to 30 days (platform/data-lifecycle/nightly-backups);
  a restore re-applies the anonymisation from the purge log before the database is used.
- The email address becomes free for a new sign-up once the account is anonymised, not before.

## Alternatives

- **Immediate anonymisation.** Rejected: a mistaken or malicious request cannot be undone, and support
  receives requests to restore accounts every week.
- **Soft delete kept forever.** Rejected: it does not erase anything and does not meet the obligation.
- **Hard delete of every row, orders included.** Rejected: accounting must keep orders seven years.

## Consequences

- An @actor:customer who changes their mind within 30 days gets the account back intact.
- Personal data lives up to 30 days after the request, plus up to 30 days in backups; the privacy
  notice says so.
- The same email cannot sign up again during the grace period.
