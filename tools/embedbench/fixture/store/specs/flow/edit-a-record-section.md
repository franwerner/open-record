---
title: Edit a record section
description: A maintainer changes one section of a record by its heading, and the binary revalidates the whole record before writing.
status: accepted
components: [records]
initiated-by: [maintainer]
body-hash: 6abb1e104d6fd2221850bdea8aa6ef0cf15336d175f4aba9c32b9ea1321cb017
---

## Purpose

@actor:maintainer changes a record without rewriting it, and without trusting line numbers from a stale
view of the file.

## Main flow

1. The maintainer runs `record edit` naming the record, a section heading and the new content.
2. The binary swaps that section.
3. The binary revalidates the whole record and writes it only if it still holds.

## Edge cases

- When new work contradicts an accepted decision, the decision is edited in place: the new choice replaces the old one and the old one moves into the alternatives.
- There is no superseded status and no second file; git carries the history.
- A question left open is marked `pending`, which constrains nothing.

## Scenarios

### Scenario: edit that breaks the record refused

- **GIVEN** a spec with a branch anchored to step 3 of its main flow
- **WHEN** the maintainer replaces the main flow with two steps
- **THEN** the edit is refused because the branch anchor no longer exists

### Scenario: hand-edited record refused

- **GIVEN** a record edited by hand since its last write
- **WHEN** the maintainer edits one of its sections
- **THEN** the edit is refused
