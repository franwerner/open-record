path: specs/flow/validate-the-store.md
title: Validate the store
description: A maintainer or CI walks the whole store and gets every problem with a stable code and a severity, including files edited by hand.
components: records
initiated-by: maintainer
---
## Purpose

@actor:maintainer knows whether the store is well formed, as a pre-commit hook or a CI gate.

## Main flow

1. The maintainer runs `validate`, over the whole store or one level of it.
2. The binary reports every problem with a stable code and a severity: missing sections, components naming directories that no longer exist, broken anchors, annotations pointing nowhere.
3. The binary compares each record's body hash and each JSON file's hash, and reports a file changed outside the binary.
4. The binary exits non-zero on any error.

## Edge cases

- `validate` repairs nothing.
- It never checks that a record is true, only that it is well formed.

## Scenarios

### Scenario: hand edit detected

- **GIVEN** a record whose body was edited in a text editor
- **WHEN** the maintainer validates the store
- **THEN** a hash mismatch is reported and the exit code is non-zero

### Scenario: clean store passes

- **GIVEN** a store written only through the binary
- **WHEN** the maintainer validates it
- **THEN** no error is reported and the exit code is zero
