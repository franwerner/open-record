---
title: Protect a project
description: A maintainer installs the guard, so the agent can write the store only through the binary and change code only inside a run task.
status: accepted
components: [guard, setup]
initiated-by: [maintainer]
body-hash: a364472f82d492cf6e37c0875332e60695c2cc3e9fa74cb17838dd459ea0d6ce
---

## Purpose

@actor:maintainer keeps the coding agent inside openrecord's rules: records only through the binary, code
only under a run.

## Main flow

1. The maintainer runs `protect` in the project.
2. The binary adds an edit-permission deny on the store and on the agent's configuration folder.
3. The binary adds an operating-system sandbox that blocks writes there from any command except the binary itself.
4. The binary adds hooks at session start, before every tool call and at the end of every turn.
5. The binary writes the part that is safe for every project into the user's own settings too.

## Edge cases

- Running it again changes nothing, and existing settings are kept.
- On Linux the sandbox needs bubblewrap and socat; without them the agent refuses to start rather than run unguarded.

## Scenarios

### Scenario: protect is idempotent

- **GIVEN** a project already protected
- **WHEN** the maintainer runs `protect` again
- **THEN** the settings files are unchanged

### Scenario: existing settings kept

- **GIVEN** a settings file with a person's own permissions
- **WHEN** the maintainer runs `protect`
- **THEN** those permissions are still there next to the guard's
