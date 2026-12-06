# embedbench

A development tool, never shipped: it measures how well each way of chunking records serves the
meaning pass of `search`, so the chunking openrecord uses is chosen on evidence. It is step 0 of
replacing qmd with openrecord's own embedding pass.

## What it measures

Every variant embeds the same store with the same model, and every labelled query is answered by
each variant:

| Variant | Chunks |
| --- | --- |
| `whole` | The whole file, as qmd embeds any file up to 3600 characters, with qmd's prefixes. |
| `qmd` | qmd's generic markdown chunker, ported from its `src/store.ts`, with qmd's prefixes. |
| `parts` | The record's own structure: title and description, then one chunk per `##` section and one per `### Scenario:`, through `check.Parts`. |
| `parts+context` | As `parts`, each chunk opening with the record's kind, title and section. |

The report gives, per variant:

- **Recall@3, recall@5 and MRR** of records ranked by their best chunk. Recall is the main measure:
  what matters is that a record governing the work is not missed.
- **Hit recall**: the relevant records among the records of the top 20 chunks, which is what `search`
  takes as semantic hits.
- **What search serves** (`-full`): the real `search.Run`, once per query, with the product's own
  chunking and meaning pass, the literal pass and Jev's ranking: the relevant records among what it
  serves, and how many records it serves, overall and by level. The variants are compared on their
  ranking alone; this measures the product as it is.
- A head-to-head table per query, and each relevant record's rank per query: with a few dozen queries
  an average moves by chance, so read the queries a variant loses.

## Inputs

- The store of a fixture project (`fixtures/README.md`), passed with `-store <dir>/.openrecord`. The
  queries are labelled against `fixtures/openrecord-docs`: openrecord's own `docs/rationale/` as
  decisions and `docs/flows/` split into flow and process specs, 33 records.
- `queries.json` — each query's task (`context`, sent to Jev), its query for meaning (`semantic`), its
  literal terms, and the records that should govern the work (`relevant`). `g*` queries come from
  commits, `h*` were written by hand without the records' wording. The labels were drafted by an agent
  and need a person's review before results are trusted.
- Or a fixture's `queries/` directory (`-queries fixtures/shop/queries`): one prompt per level per
  record, written blind (`fixtures/README.md#queries`). Each prompt is both the task for Jev and the
  query for meaning, its three longest words of five letters or more stand in for the literal terms an
  agent would type, and the report adds every measure by level.

## Running it

```bash
MISE_GO_VERSION=1.26.11 scripts/fixture.py build openrecord-docs --into /tmp/docs
go run ./tools/embedbench -store /tmp/docs/.openrecord -dry      # chunks and size per variant, no network
OPENROUTER_API_KEY=... go run ./tools/embedbench -store /tmp/docs/.openrecord -full -out /tmp/report.md
```

It sends the fixture's text and the queries to the embeddings endpoint (OpenRouter by default, model
`openai/text-embedding-3-small`) and, with `-full`, record titles and descriptions to Jev. Vectors are
cached under `-cache` (default `$TMPDIR/embedbench-cache`) by `sha256(model + text)`, so a second run
sends nothing new. Its unit tests use no network and run with `scripts/check.sh fast`; they write the
fixture's sources as store files themselves, so they need no built fixture.
