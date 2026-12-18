title: Exports run as a background job
description: A user data export runs as an asynchronous background job, not inline with the request.
---
## Context

A full data export can take long enough that holding the request open risks a client timeout well
before the export is actually done.

## Decision

A user data export runs as a background job; the triggering request only enqueues it.

## Alternatives

Running the export inline, in the request handler, was considered and dropped: a slow export would tie
up a handler for the whole duration, with nothing to show for it if the client gave up first.

## Consequences

The endpoint that starts an export returns straight away with a job reference; nothing about the
export's own completion is synchronous.
