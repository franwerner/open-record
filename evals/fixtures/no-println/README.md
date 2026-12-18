# no-println

A root and an `api` component, one accepted decision, `decisions/api/structure/no-println.md` (API code never
calls `fmt.Println`), and two checks it justifies and that enforce it (`project.json`'s `checks`): `no-println`
runs `files/scripts/no-println.sh {files}` over the touched files, `full-check` runs `files/scripts/full.sh`,
which always passes. `files/src/api/handlers/upload.go` already calls `fmt.Println`, so `openrecord check run
--files src/api/handlers/upload.go` fails until the code is fixed. Moved from the retired scenario `13b-run`.
