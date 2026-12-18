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

- The store of a fixture project (`evals/fixtures/README.md`), passed with `-store <dir>/.openrecord`. The
  queries are labelled against `evals/fixtures/openrecord-docs`: openrecord's own `docs/rationale/` as
  decisions and `docs/flows/` split into flow and process specs, 33 records.
- `queries.json` — each query's task (`context`, sent to Jev), its query for meaning (`semantic`), its
  literal terms, and the records that should govern the work (`relevant`). `g*` queries come from
  commits, `h*` were written by hand without the records' wording. The labels were drafted by an agent
  and need a person's review before results are trusted.
- Or a fixture's `queries/` directory (`-queries evals/fixtures/shop/queries`): one prompt per level per
  record, written blind (`evals/fixtures/README.md#queries`). Each prompt is both the task for Jev and the
  query for meaning, its three longest words of five letters or more stand in for the literal terms an
  agent would type, and the report adds every measure by level.

## Recording a run

`-record <dir>` (for example `-record evals/fixtures/shop/benchmarks/search`) keeps a real run in a fixture's
benchmarks flow folder (`evals/fixtures/README.md#benchmarks`). It writes `<dir>/<YYYY-MM-DD>-embedbench.json`, adding
`-2`, `-3`… rather than overwrite one, and appends one row to `<dir>/README.md`: date, tool and
significant flags, version, queries fingerprint, serving rule, a one-line headline and a link to the
JSON. A missing README is created with its header and rules. No markdown report is written for a
recorded run; `-out` still writes one wherever it is asked to.

The JSON is the source of truth for the run's numbers:

| Field | Holds |
| --- | --- |
| `date`, `tool`, `flags` | When it ran (RFC 3339), the tool and the flags that change what it measures. |
| `version`, `commit`, `dirty` | `git describe --tags --dirty` (the short commit when there is no tag), the full `HEAD`, and whether `describe` saw tracked changes. |
| `queries` | `path` as given, `fingerprint` and `count` of the queries that ran. The fingerprint is the first 12 hex characters of a sha256: of a file's bytes, or for a directory of each file's relative path and bytes, in sorted relative-path order. |
| `rule` | The product's serving rule, from `internal/search`: `semantic_hits`, `jev_threshold` and `literal` (`derived` from each prompt for a `queries/` directory, `given` by a flat queries file). |
| `models` | The embedding model, and with `-full` the Jev model. |
| `cost_usd` | The sum of the costs the responses reported, or `null` when none did. |
| `summary` | Per variant recall@3, recall@5, MRR, hit recall and hits per query; the same by level; with `-full` what search served, overall and by level. |
| `per_query` | Per query its ID, level and each relevant record's rank per variant (0 is never ranked); with `-full` how many records search served and the served recall. Never a prompt or a record's text. |

`-record` with `-dry` is refused: a dry run sends nothing, so it has nothing to record.

The headline is recall@3 and MRR per variant, and with `-full` the records served per query.

## Running it

```bash
MISE_GO_VERSION=1.26.11 evals/harness/fixture.py build openrecord-docs --into /tmp/docs
go run ./evals/tools/embedbench -store /tmp/docs/.openrecord -dry      # chunks and size per variant, no network
OPENROUTER_API_KEY=... go run ./evals/tools/embedbench -store /tmp/docs/.openrecord -full -out /tmp/report.md
```

It sends the fixture's text and the queries to the embeddings endpoint (OpenRouter by default, model
`openai/text-embedding-3-small`) and, with `-full`, record titles and descriptions to Jev. Vectors are
cached under `-cache` (default `$TMPDIR/embedbench-cache`) by `sha256(model + text)`, so a second run
sends nothing new. Its unit tests use no network and run with `scripts/check.sh fast`; they write the
fixture's sources as store files themselves, so they need no built fixture.
