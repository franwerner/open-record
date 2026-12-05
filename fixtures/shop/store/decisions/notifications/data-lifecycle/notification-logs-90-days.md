---
title: Notification logs are kept 90 days
description: The log of sent messages is kept for 90 days, then deleted.
status: accepted
serves: [specs/rule/personal-data-retention.md]
body-hash: a3402fef860e97710bfc5b7a25dcf41df735d69c70f060ffbfa351b307b37650
---

## Context

The notification log records every email, SMS and webhook delivery: recipient address or URL,
template key and version, the variables it was rendered with, status and provider events. That is
personal data: names, email addresses, phone numbers and order contents. It grows by about 30,000
rows a day. @actor:support-agent uses it to answer "I never got my confirmation", and almost every
such question is asked within a few weeks of the message.

## Decision

Notification log rows, and the webhook delivery rows with their request bodies, are kept for 90
days after they are created, then deleted.

- A purge job runs daily at 03:30 UTC and deletes rows older than 90 days in batches of 5,000, so
  it never holds long locks.
- Deletion is real deletion, not anonymisation: nothing in the log is needed for accounting, which
  relies on orders and payments (kept seven years).
- The suppression list is not part of the log: a suppressed address is kept as long as the
  suppression applies, as a SHA-256 hash of the lowercase address.
- Aggregate delivery metrics (counts per day, per template, per endpoint) are kept 13 months and
  hold no personal data.
- Template versions referenced only by purged rows become deletable afterwards
  (`decisions/notifications/domain-logic/versioned-templates.md`).
- When an account is anonymised after deletion, its log rows younger than 90 days are deleted at
  the same time, not left to age out.

## Alternatives

- **Keep the log seven years like orders.** Rejected: it would hold personal data with no purpose
  after the return window, against data minimisation.
- **30 days.** Rejected: returns are accepted for 30 days after delivery, and disputes about
  emails often come after the return window closes.
- **Anonymise instead of delete.** Rejected: an anonymised log answers no support question, so
  there is nothing left worth keeping.

## Consequences

- Questions about a message older than 90 days cannot be answered from the log.
- Abandoned webhook deliveries can be resent only while their rows exist.
- The purge is listed in `specs/rule/personal-data-retention.md` with the other retention periods.
