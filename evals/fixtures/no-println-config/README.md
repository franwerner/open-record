# no-println-config

A root and an `api` component and one accepted decision, `decisions/api/structure/no-println.md` (API code never
calls `fmt.Println`; it logs with `log.Printf`), enforced by the check `no-println`
(`files/scripts/no-println.sh {files}`, which is also its `config`, so the guard denies editing it during a
task). `files/src/api/handlers/upload.go` calls `fmt.Println`. Moved from the retired scenario
`19-run-guarantees`; its case protects the world (`world.protect`).
