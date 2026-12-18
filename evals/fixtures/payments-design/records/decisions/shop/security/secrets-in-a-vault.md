title: Credentials come from the vault
description: Provider credentials and API keys are read from the vault at start-up, never from environment variables or config files in the repository.
---
## Context

Keys in config files end up in the repository and in every copy of it.

## Decision

Every credential a service needs is read from the vault at start-up.

## Alternatives

Environment variables were dropped: they leak into logs and crash reports.

## Consequences

No secret appears in code, configuration or environment files.
