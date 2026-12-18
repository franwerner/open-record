title: Upload time
description: Large uploads stay within a latency budget under load.
components: api
qualifies: specs/flow/upload-file.md#successful-upload
---
## Purpose

Uploading a large file stays fast enough that a @actor:registered-user does not wonder if it hung.

## Scenarios

### Scenario: Large file upload

- **GIVEN** the API under normal load
- **WHEN** a 50 MB file is uploaded
- **THEN** the upload completes and is confirmed
- **MEASURE** p95 < 10 seconds
