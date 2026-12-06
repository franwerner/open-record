title: Review a search
description: A maintainer reads each served record's best part from a stored search and marks it as governing, contradicting or unrelated to the work.
components: search
initiated-by: maintainer
---
## Purpose

@actor:maintainer turns what a search surfaced into a verdict per record, since surfacing is not governing.

## Main flow

1. @actor:maintainer reads each served record's best part, the chunk closest to the query that the search returned with it.
2. @actor:maintainer reads the record's file whole when the part does not settle it.
3. @actor:maintainer marks it with `review mark` as governs, contradicts or unrelated.
4. @actor:maintainer asks `review status` whether every served record has a verdict.

## Edge cases

- A record is marked from what the search returned; nothing has to be opened first.
- A discarded record can be marked but never counts toward completion.
- An accepted record that contradicts the work stops that line of work until a person decides.

## Scenarios

### Scenario: marking from the best part

- **GIVEN** a stored search with a served record and its best part
- **WHEN** @actor:maintainer marks it without reading anything else
- **THEN** the mark is recorded

### Scenario: search complete when every served record has a verdict

- **GIVEN** a stored search whose served records were all marked
- **WHEN** @actor:maintainer asks for its status
- **THEN** it is reported complete
