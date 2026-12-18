title: The upload button disables while uploading
description: The upload control disables itself for the duration of the request.
---
## Context

A visitor clicking upload twice before the first request finishes can submit the same file twice.

## Decision

The upload button disables itself the moment a request starts, and re-enables only once it settles.

## Alternatives

Debouncing the click handler was considered and dropped: it still allows a second request if the
visitor waits past the debounce window.

## Consequences

Every upload surface in the web UI reuses the same disable-on-submit behaviour, not a bespoke guard.
