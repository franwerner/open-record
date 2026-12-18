# wrapped-errors

A root and an `api` component, one accepted decision, `decisions/api/structure/wrapped-errors.md` (every handler
wraps an error with `fmt.Errorf` and `%w` before returning it), and `files/src/api/handlers/upload.go`, which
does. No checks: an audit is the only way to verify the decision. Moved from the retired scenario
`14-compliance`; its case, in the world's setup (`world.setup`), verifies the decision through a run (one
audited task), closes it and merges its branch, then commits a change to `upload.go` that adds a size limit
and still wraps every returned error.
