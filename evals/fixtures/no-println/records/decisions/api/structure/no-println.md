title: No fmt.Println in the API
description: API code never calls fmt.Println; use the project's logger instead.
---
## Context

A stray `fmt.Println` left in API code bypasses the project's structured logger and never ends up
anywhere logs are actually collected, filtered or rate-limited.

## Decision

API code never calls `fmt.Println`.

## Alternatives

Catching this in code review alone was considered and dropped: it is exactly the kind of mechanical
rule a check should enforce on every change, not something a reviewer has to remember to look for.

## Consequences

Any API code found to call `fmt.Println` has to switch to the project's logger before it can land.
