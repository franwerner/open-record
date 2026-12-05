---
title: Declare a component
description: A maintainer declares a surface of the project with the directories it owns, and the first one creates the store.
status: accepted
components: [records]
initiated-by: [maintainer]
body-hash: bb4e6186becdee7847a8732b9eb67bda09b7be0c9536f1419506a63d7608634b
---

## Purpose

@actor:maintainer names the surfaces of the project so that every later search, scope and filing is
expressed in that vocabulary.

## Main flow

1. The maintainer runs `component add` with an id, one or more owned directories, a title and a description.
2. The binary refuses an id already declared.
3. The binary adds the entry to `components.json` and creates the folder for that component's decisions.
4. The binary answers with the declared id, its paths and its index file.

## Edge cases

- The first component declared creates the store itself; there is no separate initialisation step.
- A file belongs to the component whose declared directory is the longest match for its path.
- A component is removed only while nothing is filed under it or names it.

## Scenarios

### Scenario: first component creates the store

- **GIVEN** a repository with no store
- **WHEN** the maintainer declares a component
- **THEN** the store is created with that component's decisions folder

### Scenario: duplicate id refused

- **GIVEN** a component `api` already declared
- **WHEN** the maintainer declares `api` again
- **THEN** the command is refused and nothing changes
