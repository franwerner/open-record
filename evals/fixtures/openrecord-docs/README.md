# openrecord-docs

openrecord described by its own records: the 13 documents of `docs/rationale/` as decisions (their
"Alternatives considered" renamed to the decision format's "Alternatives", their "Related" and "History"
dropped), and `docs/flows/` split into 20 flow and process specs, one per step a person or the guard
takes. It is a snapshot of the docs as of the commit that added it, not kept in step with them.

`evals/tools/embedbench/queries.json` is labelled against these record paths. Build it with
`evals/harness/fixture.py build openrecord-docs --into <dir>` (see `evals/fixtures/README.md`).
