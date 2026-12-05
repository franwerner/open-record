---
title: Create a level
description: A maintainer creates a concern, spec type or subgroup folder, always with a title and a description of when to descend into it.
status: accepted
components: [records]
initiated-by: [maintainer]
body-hash: 78e0822fe7ae091bc9a6fa4981ba21a38ace39923cbd1bd0b8410dfe3f6da25b
---

## Purpose

@actor:maintainer creates the folders records are filed in, so that no folder appears without prose
saying when a reader should descend into it.

## Main flow

1. The maintainer runs `level add` with a coordinate: a concern under a component, a spec type, or a subgroup.
2. For a concern the catalogue knows, or one of the five spec types, the binary takes the default title and description unless flags override them.
3. For any other concern or subgroup, the binary requires both a title and a description.
4. The binary creates the folder and its `INDEX.md`.

## Errors facing the actor

- The `INDEX.md` already exists.
- The parent level does not exist.
- The coordinate is a store root or a component.

## Scenarios

### Scenario: catalogue concern gets its default description

- **GIVEN** a declared component `api`
- **WHEN** the maintainer adds the level `decisions/api/security` with no flags
- **THEN** the folder is created with the catalogue's title and description

### Scenario: subgroup without description refused

- **GIVEN** a spec type folder `specs/flow`
- **WHEN** the maintainer adds `specs/flow/checkout` without a description
- **THEN** the command is refused and no folder is created
