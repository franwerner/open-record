title: Errors are problem+json
description: API errors are returned as application/problem+json, not a bespoke error shape.
---
## Context

Every handler needs one error shape so clients can parse failures the same way everywhere.

## Decision

API errors are returned as `application/problem+json`.

## Alternatives

A bespoke `{error: string}` shape was considered and dropped: it carries no machine-readable error
code and every client would need its own ad hoc parsing.

## Consequences

A new endpoint that returns an error reuses the existing problem+json writer, not its own shape.
