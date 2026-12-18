# two-decisions-two-checks

A root and an `api` component, two accepted decisions under `decisions/api/structure/` — `decision-a.md`, which
has nothing to do with logging, and `decision-b.md` (API code never calls `fmt.Println`; it logs with `log.Printf`) — and one check
enforcing each (`project.json`'s `checks`): `check-a` runs `files/scripts/enforce-a.sh`, which always passes,
and `check-b` runs `files/scripts/enforce-b.sh {files}` over the touched files.
`files/src/api/handlers/upload.go` calls `fmt.Println`, so `check-b` fails it until the code is fixed. Moved from
the retired scenario `15-runs`; its case opens a run over both decisions in the world's setup (`world.setup`),
with `task-01` (decision A) done and `task-02` (decision B) pending.
