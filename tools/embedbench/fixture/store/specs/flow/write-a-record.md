---
title: Write a record
description: A maintainer writes a whole decision or spec through the binary, which validates it first and writes nothing when anything fails.
status: accepted
components: [records]
initiated-by: [maintainer]
body-hash: dfde8099d9f50d979208112feb72ef5c11d5022321a7f23681eced5ae9739771
---

## Purpose

@actor:maintainer settles something so it outlives the conversation, and the store never holds a
malformed record.

## Main flow

1. The maintainer chooses the kind: a decision if someone who only uses the product would not notice, a spec if they would.
2. The maintainer runs `record write` with the path, title, one-line description, status, relations and body.
3. The binary runs the same checks `validate` runs: frontmatter, named components, actors and records, required sections, branch anchors, anchor collisions, dependency cycles.
4. The binary stamps the body hash and writes the file.
5. The binary answers with what the record touches: a spec's anchors and serving decisions, or a decision's dependents.

## Errors facing the actor

- Any failing check: nothing is written and the reply lists the findings.
- The existing record was edited by hand since its last write: the write refuses rather than laundering the edit.
- A run task is in progress in this worktree: the write is refused.

## Scenarios

### Scenario: malformed record never written

- **GIVEN** a decision body missing its alternatives section
- **WHEN** the maintainer writes it
- **THEN** nothing is written and the reply names the missing section

### Scenario: hand-edited record not overwritten

- **GIVEN** a record whose body no longer matches its stamped hash
- **WHEN** the maintainer writes over it
- **THEN** the write is refused and the file is untouched
