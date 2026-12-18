title: No fmt.Println in the API
description: API code never calls fmt.Println; it logs with log.Printf from the standard library.
---
## Context

A stray `fmt.Println` in API code writes to stdout with no timestamp and never reaches the logs anyone
reads.

## Decision

API code never calls `fmt.Println`; it logs with `log.Printf` from the standard library.

## Alternatives

Leaving it to code review was dropped: a mechanical rule belongs in a check.

## Consequences

Every `fmt.Println` in API code is replaced with `log.Printf` before it lands.
