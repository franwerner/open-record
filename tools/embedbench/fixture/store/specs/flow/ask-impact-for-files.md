---
title: Ask the impact of a change
description: A maintainer asks, for a set of files or one record, everything that governs it, follows from it and verifies it, through declared links only.
status: accepted
components: [records, verify]
initiated-by: [maintainer]
body-hash: 73fc73e931154513bf53974c036f8af25e5aae54684af5632025bb24216161ca
---

## Purpose

@actor:maintainer gets in one answer what governs some files, or a record's whole neighbourhood.

## Main flow

1. The maintainer runs `impact` with files or with a record.
2. The binary validates the store and refuses to answer over an invalid one.
3. For files, the binary answers the decisions of every component containing them, every spec naming those components, the quality specs qualifying those specs, and the checks and tests covering each.
4. For a record, the binary answers what serves it, what depends on it and what verifies it.

## Edge cases

- Only links the store declares are followed, never text that happens to match.

## Scenarios

### Scenario: impact refused over an invalid store

- **GIVEN** a store with a record edited by hand
- **WHEN** the maintainer asks the impact of a file
- **THEN** the command refuses and reports the store is invalid

### Scenario: files return the decisions of their component

- **GIVEN** a component `api` owning `src/api` with two decisions
- **WHEN** the maintainer asks the impact of `src/api/user.go`
- **THEN** both decisions are in the answer
