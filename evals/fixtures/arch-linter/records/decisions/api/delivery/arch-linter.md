title: go-arch-lint enforces the layering
description: Architecture layers are enforced with go-arch-lint.
---
## Context

The layering decided in decisions/api/structure/layers.md has no automatic enforcement yet: nothing
stops a future change from adding the one infrastructure import that breaks it, and a reviewer does not
always catch it by reading a diff.

## Decision

go-arch-lint checks the architecture layers on every change, failing the build if the domain package
ever imports an infrastructure package.

## Alternatives

Relying on code review alone was considered and rejected: a layering violation is easy to miss in a
large diff, and a linter catches it deterministically every time.

## Consequences

The project carries a `.go-arch-lint.yml` configuration file naming the layers and the allowed import
directions, which has to be kept in sync if a new layer is introduced.
