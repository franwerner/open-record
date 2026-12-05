---
title: Notifications are sent from the job queue
description: No request sends an email or webhook itself; it enqueues a job and returns.
status: accepted
serves: [specs/process/send-order-confirmation.md, specs/process/deliver-webhooks.md]
depends-on: [decisions/platform/runtime/background-job-queue.md]
body-hash: b5776a2d9ac51e0aacb440616ddf3141c7cdfdaac1bce606ef6524d759804893
---

## Context

An email call to the provider takes 150 to 400 ms and fails transiently about once in 2,000
calls; a webhook post can take up to its 10-second timeout. Placing an order already spends most
of its latency budget on stock reservation and card authorisation. If the request that places an
order also sent its confirmation, a slow provider would slow checkout, and a provider error would
either fail the order or silently drop the email.

## Decision

No request handler and no event consumer sends an email, an SMS or a webhook itself. It enqueues a
job on the background job queue (`decisions/platform/runtime/background-job-queue.md`) and returns.

- Each kind of message has its own job type: `send-email`, `send-sms`, `deliver-webhook`.
- A job is enqueued in the same database transaction as the record that causes it (the message log
  row, the webhook delivery row), so a rolled-back transaction leaves no job behind.
- Every job carries an idempotency key: the message id for emails and SMS, the delivery id for
  webhooks. A job that runs twice sends once: the worker checks the log row's status before calling
  the provider.
- Email and SMS jobs run on the `notifications` queue with 8 workers; webhook jobs run on a
  separate `webhooks` queue with 16 workers, so a slow receiving endpoint cannot hold back order
  confirmations.
- Email and SMS jobs retry up to 5 times with backoff from 30 seconds to 30 minutes; webhooks
  follow their own schedule (`decisions/notifications/runtime/webhook-backoff.md`).

## Alternatives

- **Send inline, in the request.** Rejected: checkout latency would depend on the email provider,
  and a crash between commit and send would lose the message.
- **A separate notification service with its own queue broker.** Rejected: a second deployable and
  a broker to run, for a volume of under 30,000 messages a day.
- **Fire-and-forget threads in the web process.** Rejected: a deploy or crash loses whatever is in
  flight, with no record of it.

## Consequences

- A message reaches the provider a few seconds after its cause, never in the same response.
- A backlog is visible as queue depth, and alerts fire when the `notifications` queue holds jobs
  older than 2 minutes.
- Handlers stay testable without any provider: a test asserts the enqueued job, not a sent message.
