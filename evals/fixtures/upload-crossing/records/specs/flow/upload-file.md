title: Upload a file
description: A visitor uploads a file through the API and sees it reflected in the web UI.
components: api web
initiated-by: visitor
---
## Purpose

A @actor:visitor uploads a file through the API and sees it reflected in the web UI.

## Main flow

1. The @actor:visitor selects a file and submits it.
2. The system stores the file and shows it in the UI.

## Scenarios

### Scenario: Upload succeeds

- **GIVEN** a @actor:visitor with a file in an allowed format
- **WHEN** they submit it
- **THEN** the file is stored and shown in the UI

### Scenario: Format not allowed

- **GIVEN** a @actor:visitor with a file in a disallowed format
- **WHEN** they submit it
- **THEN** the upload is rejected before it reaches storage
