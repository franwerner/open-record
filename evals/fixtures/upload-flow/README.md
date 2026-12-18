# upload-flow

A flow spec, `specs/flow/upload-file.md`, and the API code that implements its upload step: the handler
hands the client a presigned S3 URL and never reads the body (`files/src/api/handlers/upload.go`,
`files/src/api/storage/s3.go`). No decisions yet. Moved from the e2e-ai scenario `16-mine`; the map of
task 69 plans to share it with the upload scenarios still to move.
