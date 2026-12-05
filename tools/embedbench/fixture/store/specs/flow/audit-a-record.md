---
title: Audit a record against the code
description: A maintainer names one record and gets, claim by claim, whether the code it governs still holds it, contradicts it or does not speak to it.
status: accepted
components: [verify]
initiated-by: [maintainer]
body-hash: a79e0e937da0ccf117c206ced99854eb61ffb4ef912898a9aaf24a7d41f09a4c
---

## Purpose

@actor:maintainer finds out whether a record is still true of the code, which no check can say.

## Main flow

1. The maintainer names one record to the audit skill.
2. The skill lists what the record claims.
3. The skill finds the code the record governs through the declared components and reads it whole.
4. The skill gives one verdict per claim with a file and a line: holds, contradicted or unverifiable.

## Edge cases

- It starts from one named record, never a whole level.
- If the declared directories no longer exist, it stops and says there is nothing to audit against.
- Unverifiable is not drift: a record can be mostly why and still be healthy.
- It writes nothing; a person decides whether the code or the record is wrong.

## Scenarios

### Scenario: contradicted claim reported with its line

- **GIVEN** a decision saying limits are applied at the gateway and a handler that applies its own limit
- **WHEN** the maintainer audits the decision
- **THEN** that claim is contradicted, with the handler's file and line

### Scenario: missing directories stop the audit

- **GIVEN** a record whose component's directories were deleted
- **WHEN** the maintainer audits it
- **THEN** the audit stops and says there is nothing to audit against
