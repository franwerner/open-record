title: Go is the implementation language
description: The service is written in Go.
---
## Context

The service needs one implementation language, consistent across every surface.

## Decision

The service is written in Go.

## Alternatives

A mixed-language backend was considered and dropped: it buys nothing here and taxes every future hire.

## Consequences

Every backend package is Go; a build step that is not `go build` does not belong in this repository.
