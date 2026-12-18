# roadmap-waves

An `api` component and six records whose relations alone order the roadmap (`openrecord run roadmap`): `base`
(Postgres) and `lonely` (JSON over HTTP), decisions with no relation, are wave 0; `child` (pgx) depends on
`base` and serves the `upload` spec, so it is wave 1 and `upload` wave 2; `draft` (PDF reports) is a
**pending** decision serving the `export` spec, so `export` is blocked and `draft` is no work at all. No code
yet: `src/api/` is empty. Moved from the retired scenario `21-run-roadmap`; the same store shape is tested
without an agent in `e2e/runs/run_roadmap_test.go`.
