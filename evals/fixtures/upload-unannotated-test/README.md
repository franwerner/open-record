# upload-unannotated-test

A flow spec, `specs/flow/upload-file.md`, with two scenarios, "Successful upload" and "File too large", and
the API code it describes: `files/src/api/upload.go` and a test of the too-large case,
`files/src/api/upload_test.go`, with no `@record:` annotation yet. Moved from the retired scenario
`10-annotations`: the test is to be annotated with the scenario's anchor, `#file-too-large`, and the
production code left alone.
