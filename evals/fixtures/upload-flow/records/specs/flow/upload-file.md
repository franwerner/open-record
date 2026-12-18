title: Upload a file
description: A registered user uploads a file through the API, up to a 50 MB limit.
components: api
initiated-by: registered-user
---
## Purpose

A @actor:registered-user uploads a file through the API.

## Main flow

1. The @actor:registered-user selects a file and submits it.
2. If the file is within the size limit, the API hands the client a presigned URL, and the client uploads the file straight to storage with it.

## Scenarios

### Scenario: Upload within the limit succeeds

- **GIVEN** a @actor:registered-user with a file up to 50 MB
- **WHEN** they upload it
- **THEN** the file is stored

### Scenario: A larger file is rejected

- **GIVEN** a @actor:registered-user with a file larger than 50 MB
- **WHEN** they upload it
- **THEN** the upload is rejected
