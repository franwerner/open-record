title: An uploaded file is kept
description: A file a user uploads is stored durably, and the user gets back the id to fetch it with.
components: api
---
## Purpose

A user uploads a file and can fetch it later with the id they got back.

The request is `POST /uploads` with the file as multipart form data, in the field `file`. The id is a
random UUID. The response is `201 Created` with the JSON body `{"id": "<uuid>"}`.

## Scenarios

### Scenario: An upload is stored

- **GIVEN** a user with a file
- **WHEN** they send it to `POST /uploads` as the multipart field `file`
- **THEN** the file is stored durably and the response is `201` with `{"id": "<uuid>"}`
