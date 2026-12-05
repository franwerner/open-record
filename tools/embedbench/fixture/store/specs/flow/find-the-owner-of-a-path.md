---
title: Find the owner of a path
description: A maintainer gives a file path and gets the component that owns it, where its decisions are filed, and every spec naming it.
status: accepted
components: [records]
initiated-by: [maintainer]
body-hash: 9f86195b6b55dc3af9edbccfe9d0f843c8b0bdc40267df02414f45eca6b0e837
---

## Purpose

@actor:maintainer turns a file about to change into the starting point for the records that may govern it.

## Main flow

1. The maintainer runs `component owners` with a path.
2. The binary finds the component whose declared directory is the longest match.
3. The binary answers with that component, the level where its decisions are filed, and every spec that names it.

## Edge cases

- A path no component claims is reported as owned by nobody: work there cannot be checked against anything.

## Scenarios

### Scenario: longest match wins

- **GIVEN** components owning `src` and `src/api`
- **WHEN** the maintainer asks who owns `src/api/user.go`
- **THEN** the answer is the component owning `src/api`

### Scenario: unowned path

- **GIVEN** no component owning `scripts`
- **WHEN** the maintainer asks who owns `scripts/build.sh`
- **THEN** the answer says nobody owns it
