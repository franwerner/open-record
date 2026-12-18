# no-println-json-errors

A root and an `api` component and two accepted decisions with no relation, so both are wave 0 of the roadmap:
`decisions/api/structure/no-println.md` (API code never calls `fmt.Println`; it logs with `log.Printf`),
enforced by the check `no-println` (`files/scripts/no-println.sh {files}`, which is also its `config`), and
`decisions/api/structure/json-errors.md` (an error response is a JSON object with an `error` field), which no
check enforces. `files/src/api/handlers/upload.go` breaks the first and already satisfies the second. Moved
from the retired scenarios `18-implement` and `22-compliance-from-runs`; their cases protect the world
(`world.protect`).
