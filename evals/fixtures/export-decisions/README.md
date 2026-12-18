# export-decisions

A root and an `api` component, and two decisions under `decisions/api/exports/`: `background-job.md`, accepted
(an export runs as a background job), and `csv-encoding.md`, pending (the CSV export is UTF-8 with a BOM),
drafted by someone else and never read by the person. `files/src/api/jobs/export.go` is the export job, with a
TODO for a retry policy no record settles. Moved from the retired scenario `17-gaps`; its case opens a run over
both decisions in the world's setup (`world.setup`), with two gaps: `retry-policy` (`missing`, blocking the
task of the background job) and `csv-encoding-confirm` (`pending`, on `csv-encoding.md`, blocking its task).
