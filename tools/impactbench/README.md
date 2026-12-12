# impactbench

A development tool, never shipped: it measures how well what governs a code change is found from the
files it touches — `openrecord impact --files` ranked against the task, and the `search` over the whole
store beside it (task 28). Nothing in the product changes; it calls the product's own
`governance.ImpactFilesRanked`, `search.Run`, embeddings client and Jev client.

## What it measures

For every labelled task of a fixture (`fixtures/README.md#tasks`) — the task text is both `--context`
and the one `--question`; the literal terms are derived from it as `tools/embedbench` and `tools/reviewbench`
derive them — over a copy of the store, one call at a time, with the embeddings and Jev clients metered:

1. **Ranked impact.** `impact --files <the task's files>` with the task: its scope is exactly the records
   the unranked `impact --files` names for those files, and the ranking serves some and discards the rest.
2. **Global search.** `search` with no `--for`, over the whole store.
3. **Grading against the labels.** The task's `governs` split into **inside** — the records in impact's
   scope — and **outside**, which only the search can reach.

The report gives:

- ranked impact: the share of inside governs it served, records served per task, scope per task
  (served and discarded), and noise per task — served records that neither govern the task nor are in
  its `also`;
- search: the share of outside governs it served, the share of all governs, and records served per task;
- both together: the share of all governs either served, and the records handed to the agent per task
  (every record either served, once);
- the same by component, the one that owns the task's first file (`none` when no component does);
- the median and p90 per task of the embeddings, Jev and whole-call times of each call, and the requests,
  tokens and cost of every call kind (impact embeddings, impact Jev, search embeddings, search Jev).

Shares are pooled over every task's labels — found over labelled, not a mean of per-task shares — and
read `-` when nothing was labelled. `-raw` writes every per-task number, the scope and the paths each
call served.

## Inputs

- `-store <dir>/.openrecord`: a fixture project built with `scripts/fixture.py` (`fixtures/README.md`).
  Only the store is copied; the copy has no `.git`, so code annotations are found by walking it, and a
  built fixture holds no code.
- `-tasks fixtures/shop/tasks`: the fixture's `tasks/` directory.
- `-cache <dir>`: the embedding vector cache (default `$TMPDIR/impactbench-cache`), keyed like the
  product's, so a second run embeds only what it has not seen.
- `-limit N` runs only the first N tasks by ID.
- `OPENROUTER_API_KEY` from the environment. `OPENRECORD_EMBEDDINGS_ENDPOINT` and
  `OPENRECORD_JEV_ENDPOINT` redirect the product clients as they do in the product.

## Running it

```bash
MISE_GO_VERSION=1.26.11 scripts/fixture.py build shop --into /tmp/shop
go run ./tools/impactbench -store /tmp/shop/.openrecord -tasks fixtures/shop/tasks -dry
OPENROUTER_API_KEY=... go run ./tools/impactbench -store /tmp/shop/.openrecord \
  -tasks fixtures/shop/tasks -limit 4 -out /tmp/impact.md -raw /tmp/impact.json
```

`-dry` sends nothing: it runs the same impact and search with a flat embedder and a scorer that scores
nothing, and prints the grading and how many calls each kind would make, with roughly how many input
tokens (four characters a token). Impact's scope, and so the inside/outside split, is exact; what each
call served is a lower bound, since a real run also serves what Jev scores above 0.5.

## Recording a run

`-record <dir>` (for example `-record fixtures/shop/benchmarks/impact`) keeps a real run in a fixture's
benchmarks flow folder (`fixtures/README.md#benchmarks`) through `tools/benchhistory`, as
`tools/reviewbench` does (`tools/reviewbench/README.md#recording-a-run`): it writes
`<dir>/<YYYY-MM-DD>-impactbench.json` and appends one row to `<dir>/README.md`.

| Field | Holds |
| --- | --- |
| `queries` | `path` of the `tasks/` directory as given, its `fingerprint` (the same hash a query set gets, over the task files) and `count` of the tasks that ran. |
| `rule` | The product's serving rule, with `literal: derived`. |
| `models` | The embeddings and Jev models. |
| `cost_usd` | The sum of the costs the responses reported, or `null` when none did. |
| `summary` | `overall` and `by_component`: the shares and per-task numbers of the report. |
| `per_query` | Per task its ID, component and counts: scope, inside and outside governs, served and found by each call, noise, governs found together and records handed. Never the task text or a record path. |

`date`, `tool`, `flags`, `version`, `commit` and `dirty` are as in every recorded run. `-record` with
`-dry` is refused. The headline is impact's share of inside governs with its served, scope and noise per
task, the search's share of outside governs, and the share of governs found together with the records
handed per task.

## Cost

A real run sends, per task, one embeddings and one Jev call for the ranked impact (none when its files
name no record) and one of each for the search; the first call embeds what it ranks, and later calls send
only what the cache lacks. Read `-dry` first and try `-limit` before a full run. The unit tests use
local doubles and no network, and run with `scripts/check.sh fast`.
