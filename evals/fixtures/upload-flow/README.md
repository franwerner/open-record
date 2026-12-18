# upload-flow

A flow spec, `specs/flow/upload-file.md`, and the API code that implements its upload step: the handler
hands the client a presigned S3 URL and never reads the body (`files/src/api/handlers/upload.go`,
`files/src/api/storage/s3.go`). The spec agrees with the code: the client uploads straight to storage with the
presigned URL. No decisions yet. Moved from the retired scenario `16-mine`; also the world of `04-quality`'s case.
`upload-body` is the same project before the change to presigned URLs.
