title: API handler errors are wrapped with context
description: Every handler wraps an error with fmt.Errorf and %w before returning it.
---
## Context

An error returned straight out of a handler with no annotation makes it impossible to tell, later,
which call produced it or what it was trying to do.

## Decision

Every handler wraps an error with `fmt.Errorf("...: %w", err)` before returning it, naming what was
being attempted.

## Alternatives

Logging the error inline at the point of failure was considered and dropped: it duplicates whatever
structured logging already wraps the handler, and the caller still gets a bare, unannotated error.

## Consequences

A handler returning an error with no wrapping is a bug in the handler, not an acceptable style choice.
