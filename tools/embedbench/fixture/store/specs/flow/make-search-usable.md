---
title: Make search usable
description: "A maintainer builds the project's search index once and checks that the embedding and ranking models are reachable."
status: accepted
components: [search, setup]
initiated-by: [maintainer]
body-hash: 79cd1fa50c4fd6d9f70972d3a9e08c378b74ecc94db7193d6e69ccc5b77594b3
---

## Purpose

@actor:maintainer prepares a project so that `search` works, since search has no degraded mode.

## Main flow

1. The maintainer checks the semantic engine with its status command, which says whether it is installed, whether it runs and what is missing.
2. The maintainer builds the project's own index, one collection per component plus one for specs.
3. The maintainer checks the ranking model with `jev status`, which says whether the key is set and the endpoint answers.
4. A later index run only adds what is missing.

## Edge cases

- The index is the project's own, never a global one.
- Model choices and credentials go in the project's git-ignored environment file.

## Scenarios

### Scenario: search refused before the index exists

- **GIVEN** a project whose collections are not indexed
- **WHEN** a search is run
- **THEN** it fails before anything is served and names the command that builds the index

### Scenario: missing key reported without its value

- **GIVEN** no ranking key in the environment
- **WHEN** the maintainer checks the ranking model's status
- **THEN** the report says the key is absent and sends no request
