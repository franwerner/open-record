title: No fmt.Println in the API
description: API code never calls fmt.Println; it logs with the standard library's log.Printf instead.
---
## Context

A stray `fmt.Println` left in API code writes to standard output, which the API's process discards, and
never ends up where logs are actually collected, filtered or rate-limited.

## Decision

API code never calls `fmt.Println`; it logs with the standard library's `log.Printf`.

## Alternatives

Catching this in code review alone was considered and dropped: it is exactly the kind of mechanical
rule a check should enforce on every change, not something a reviewer has to remember to look for.

## Consequences

Any API code found to call `fmt.Println` has to switch to `log.Printf` before it can land.
