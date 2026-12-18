title: Upload a file
description: A registered user uploads a file under a size limit.
components: api
initiated-by: registered-user
---
## Purpose

A @actor:registered-user uploads a file to their account.

## Main flow

1. The @actor:registered-user selects a file and submits it.
2. The system stores the file and confirms the upload.

## Scenarios

### Scenario: Successful upload

- **GIVEN** a @actor:registered-user with a file under the size limit
- **WHEN** they submit it
- **THEN** the upload is confirmed
