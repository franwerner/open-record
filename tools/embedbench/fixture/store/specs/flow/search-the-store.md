---
title: Search the store
description: A maintainer searches a scope of the store by wording, by meaning and by ranking against the task, and gets the records that earn it plus the discarded rest.
status: accepted
components: [search]
initiated-by: [maintainer]
body-hash: b96afe4919330d1768d1456c133cc049e8b32fda444467afdc62e01e91e998c6
---

## Purpose

@actor:maintainer finds the records a descent did not reach, without any model deciding which of them
govern the work.

## Main flow

1. The maintainer runs `search` with a scope, literal terms, a query for meaning and a sentence describing the work.
2. The binary scans every scoped record literally.
3. The binary asks the semantic engine for records close in meaning.
4. The ranking model scores every scoped record from its title and description against the work.
5. The binary serves the top-ranked records plus every literal and semantic hit, and lists the rest as discarded.
6. The binary stores the search so it can be reviewed.

## Edge cases

- There is no unscoped search.
- Records the descent already found can be omitted.
- A record's body is never sent to the ranking model.
- No search proves an absence.

## Scenarios

### Scenario: semantic hit served despite a low score

- **GIVEN** a record the ranking model scores low but the meaning pass hits
- **WHEN** the maintainer searches
- **THEN** the record is served

### Scenario: search refused without the ranking key

- **GIVEN** no ranking key in the environment
- **WHEN** the maintainer searches
- **THEN** the command fails before anything is served or stored
