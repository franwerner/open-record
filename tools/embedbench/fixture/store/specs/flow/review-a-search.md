---
title: Review a search
description: A maintainer opens each served record from a stored search and marks it as governing, contradicting or unrelated to the work.
status: accepted
components: [search]
initiated-by: [maintainer]
body-hash: 0d4f0570348d67c6af0f96f6554bc4f949ca80c6f2c51cdec38b68b5760e1ca1
---

## Purpose

@actor:maintainer turns what a search surfaced into a verdict per record, since surfacing is not governing.

## Main flow

1. The maintainer opens a served record with `review open`, reading the snapshot taken at search time.
2. The maintainer marks it with `review mark` as governs, contradicts or unrelated.
3. The maintainer asks `review status` whether every served record has a verdict.

## Edge cases

- A record cannot be marked before it has been opened.
- A discarded record can be opened and marked but never counts toward completion.
- An accepted record that contradicts the work stops that line of work until a person decides.

## Scenarios

### Scenario: marking before opening refused

- **GIVEN** a stored search with a served record never opened
- **WHEN** the maintainer marks it
- **THEN** the mark is refused

### Scenario: search complete when every served record has a verdict

- **GIVEN** a stored search whose served records were all opened and marked
- **WHEN** the maintainer asks for its status
- **THEN** it is reported complete
