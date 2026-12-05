---
title: The public API is versioned in the URL
description: The public API carries its major version in the path, and a version is supported for 12 months after the next one ships.
status: accepted
body-hash: 6566fdc71c4baf3ed50f3f407f374ed713413c3c633835cc3e4f44f51bcf4a16
---

## Context

The public API is used by @actor:merchant's own integrations, by partner tools and by the
warehouse scanners, none of which deploy when Shopfront does. A breaking change, such as a renamed
field, a new required parameter or a changed status value, would break them silently. Some changes
are unavoidable over the years, so the API needs a way to change shape without stranding its
callers, and callers need to know how long the version they use will work.

## Decision

The public API carries its major version in the path, and a version is supported for 12 months
after the next one ships.

- Every endpoint lives under `/v1/…`, `/v2/…`; a request without a version gets `404`.
- Within a version, only additive changes are allowed: new endpoints, new optional parameters, new
  response fields and new event types. Clients must ignore fields they do not know.
- Removing or renaming a field, changing a type or a meaning, or adding a required parameter needs
  a new major version.
- When version N+1 ships, version N keeps working for 12 months. Its responses carry
  `Deprecation: true` and a `Sunset` header with the date, and @actor:merchant is emailed when it
  ships, at 6 months and at 1 month before.
- After the sunset date, version N answers `410 Gone` with a link to the migration guide.
- At most two major versions are live at once; a third is not released until the oldest is retired.
- Webhook payloads follow the version chosen for each endpoint when it is configured.
- Contract tests per version run in CI and fail on any non-additive change.

## Alternatives

- **Version in a header.** Rejected: invisible in logs and links, and easy for callers to omit.
- **Date-based versions per request.** Rejected: every handler would carry many small behaviour
  switches.
- **Never break, only add.** Rejected: mistakes in early resources would stay forever.

## Consequences

- Two versions must be maintained side by side for up to 12 months.
- Callers get a fixed, announced window instead of surprise breakage.
