---
title: Deploy the skills
description: A maintainer writes the skills, subagents and shared files the binary ships into an agent configuration directory, updating only what deploy wrote.
status: accepted
components: [setup]
initiated-by: [maintainer]
body-hash: e1d1024eebce990983cc33f619b0e8d3f458c5a168cab56c603da0f80fa47a2a
---

## Purpose

@actor:maintainer gives the coding agent the skills that explain openrecord's processes, kept in step with
the installed binary.

## Main flow

1. The maintainer runs `deploy`, with a target directory or the user's own configuration by default.
2. The binary writes every shipped skill, subagent and shared file into the target.
3. The binary records each written file and its hash in a manifest inside the target.
4. On a later deploy, the binary updates its own files, removes the ones a newer build no longer ships, and keeps files a person edited.

## Edge cases

- A manifest entry pointing outside the target is never followed.
- A symlink a person put inside the target is followed.

## Scenarios

### Scenario: locally edited skill kept

- **GIVEN** a skill file deploy wrote and a person then edited
- **WHEN** a newer build that no longer ships it is deployed
- **THEN** the edited file is kept

### Scenario: retired file removed

- **GIVEN** a file deploy wrote, unchanged since
- **WHEN** a newer build that no longer ships it is deployed
- **THEN** the file is removed
