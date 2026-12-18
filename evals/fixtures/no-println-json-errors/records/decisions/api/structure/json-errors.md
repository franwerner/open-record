title: API errors are JSON objects
description: An API error response is a JSON object with an error field.
---
## Context

Clients parse error responses; a plain-text error breaks every one of them.

## Decision

An API error response is a JSON object with an `error` field holding a human-readable message.

## Alternatives

Plain-text errors were dropped: clients would need a second parser.

## Consequences

A handler writing an error response encodes `{"error": "..."}`.
