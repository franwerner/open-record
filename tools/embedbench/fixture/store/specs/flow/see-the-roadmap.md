---
title: See the roadmap
description: A maintainer lists every accepted record whose code is not known to satisfy it yet, in waves ordered by the relations the store declares.
status: accepted
components: [runs]
initiated-by: [maintainer]
body-hash: fc8d9771e4f835c7ff29add91cfaae5b392d2e4f728a7b870881cc2005103abb
---

## Purpose

@actor:maintainer sees what is left to implement and in which order, recomputed on every call.

## Main flow

1. The maintainer runs `run roadmap`.
2. The binary takes every accepted record whose code is not known to satisfy it.
3. The binary orders them by declared relations: a decision before its dependents, a decision before the spec it serves, a spec before the quality spec qualifying it.
4. Records with nothing to wait on form wave 0; each next wave waits on the one before.

## Edge cases

- A blocked record stands aside with what blocks it, and so does everything waiting on it.
- Records already done and pending records are absent.
- Records another run holds are marked with that run.

## Scenarios

### Scenario: dependent decision in a later wave

- **GIVEN** decision B depends on decision A and neither is implemented
- **WHEN** the maintainer reads the roadmap
- **THEN** A is in an earlier wave than B

### Scenario: pending record absent

- **GIVEN** a record with status pending
- **WHEN** the maintainer reads the roadmap
- **THEN** the record is not listed
