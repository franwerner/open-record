# upload-body

A flow spec, `specs/flow/upload-file.md`, whose API stores the uploaded file, and the code that does it: the
handler reads the whole request body into memory (`files/src/api/handlers/upload.go`). An unrelated accepted
decision, `decisions/api/contracts/error-format.md` (errors are problem+json), governs the same component.
Moved from the retired scenario `16-capture`, whose work is to change this upload to a presigned S3 URL and
capture what it settled; `upload-flow` is the same project after that change.
