---
title: Email templates are versioned
description: Each email template has versions, and a sent email records which version it used.
status: accepted
body-hash: cd2c2444a963352f0c2e3ff85272217f2e116b8afc43c9fb3a881d3575fe6e15
---

## Context

Email wording changes often: legal text in the footer, a new returns paragraph, a seasonal banner.
When @actor:customer disputes what an email said, @actor:support-agent needs to see the exact
email that went out, not today's template. A template edited in place also changes every message
still waiting in the queue, so a typo fixed at 10:00 can produce a mix of old and new wording in
the same minute.

## Decision

Each email template, identified by a key such as `order-confirmation`, has numbered versions, and
every sent email records the key and version it was rendered with.

- A version holds the subject, the HTML and text bodies, and one translation per supported locale.
- A version is a `draft` until published; publishing makes it immutable and the current version of
  its key. Fixing a published version means publishing a new one.
- A message is rendered when its job runs, with the version that was current when the message was
  enqueued; that version number is stored on the message log row.
- @actor:merchant edits drafts in the back office and sends a test to their own address before
  publishing; publishing needs the `notifications.templates.publish` permission.
- Old versions stay as long as any message log row refers to them, and at least 90 days, the
  lifetime of the notification log.
- Template variables are declared per key; a draft using an undeclared variable cannot be
  published.

## Alternatives

- **Edit templates in place, no history.** Rejected: a dispute cannot be answered, and an edit
  changes messages already in the queue.
- **Store the full rendered email for every message.** Rejected: about 60 KB per message, 25,000
  times a day, all of it personal data, for something the version plus the stored variables can
  reproduce.
- **Keep templates in the code repository.** Rejected: every wording change would need a release,
  and @actor:merchant could not change copy alone.

## Consequences

- Any sent email can be re-rendered as it was, from its version and its stored variables.
- Templates accumulate versions; the back office lists only the current one and the drafts.
- A version cannot be deleted while a message refers to it.
