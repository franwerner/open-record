# upload-load-test

A flow spec, `specs/flow/upload-file.md`, and a quality spec qualifying it, `specs/quality/upload-time.md`
(a 50 MB upload under 10 seconds at the p95, verified nowhere yet: `validate` warns `quality-unverified`), with
the files a person uses to load-test the upload on their own machine: `files/compose.load.yaml` and
`files/load/upload.js` (k6). No checks and no sandboxes. Moved from the retired scenario `11-sandbox`: the
load test is registered as a sandbox that approximates the quality scenario.
