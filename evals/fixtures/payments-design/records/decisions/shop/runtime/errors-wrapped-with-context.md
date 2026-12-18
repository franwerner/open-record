title: Errors are wrapped with context
description: Every error returned up the call stack is wrapped with what the function was doing, using %w, never returned bare or as a new string.
---
## Context

An error that reaches a log as `sql: no rows` says nothing about which operation failed.

## Decision

Every error a function returns from a call it made is wrapped with `fmt.Errorf("<what it was doing>: %w", err)`. Errors are never compared by their text.

## Alternatives

Returning errors bare was dropped: the path to the failure is lost.

## Consequences

Code review checks every returned error is wrapped, in every module.
