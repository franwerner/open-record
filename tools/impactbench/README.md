# impactbench

A development tool, never shipped: it measures how well what governs a code change is found from the
files it touches — `openrecord impact --files` ranked against the task, and the `search` over the whole
store beside it (task 28). Nothing in the product changes; it calls the product's own
`governance.ImpactFilesRanked`, `search.Run`, embeddings client and Jev client.

## What it measures

For every labelled task of a fixture (`fixtures/README.md#tasks`), over a copy of the store, one call at
a time, with the embeddings and Jev clients metered:

1. **Params.** The task's `--context`, `--question` values and `--literal` terms (see
   [Writing the params](#writing-the-params)). Both calls below run with the same params.
2. **Ranked impact.** `impact --files <the task's files>` with the task: its scope is exactly the records
   the unranked `impact --files` names for those files, and the ranking serves some and discards the rest.
3. **Global search.** `search` with no `--for`, over the whole store.
4. **Grading against the labels.** The task's `governs` split into **inside** — the records in impact's
   scope — and **outside**, which only the search can reach.

The report gives:

- params: how they were written, the questions and literal terms per task, and every task that got no
  valid params — named with the reason, and not measured;
- ranked impact: the share of inside governs it served, records served per task, scope per task
  (served and discarded), and noise per task — served records that neither govern the task nor are in
  its `also`;
- search: the share of outside governs it served, the share of all governs, and records served per task;
- both together: the share of all governs either served, and the records handed to the agent per task
  (every record either served, once);
- the same by component, the one that owns the task's first file (`none` when no component does);
- walk: what a review would get with no ranking before it, hop by hop and cumulative. Hop 0 is every
  record impact names for the task's files, unranked, plus what the search served; each of the next two
  hops follows `serves`, `depends-on` and `qualifies` (both ways) from the records the review kept in
  the hop before. The task's labels stand in for the review: it keeps a record listed in `governs` or
  `also`. It gives the records reviewed per task and the share of governs and of also found by each hop;
  it calls no model beyond the two calls above;
- the median and p90 per task of the embeddings, Jev and whole-call times of each call, and the requests,
  tokens and cost of every call kind (impact embeddings, impact Jev, search embeddings, search Jev, and
  the asker's chat requests).

Shares are pooled over every task's labels — found over labelled, not a mean of per-task shares — and
read `-` when nothing was labelled. `-raw` writes every per-task number, the params, the scope and the
paths each call served and discarded, Jev's score of every record in impact's scope (`scope_scores`, which the
product never outputs), a second search per task with every record of impact's scope passed as `--omit` (`outside`: what it
served, which of those had a literal hit, and for every record it scoped the meaning pass's score, Jev's score
and its best part), and how the params were written (`ask`: mode, model, whether they
were reused and the `-params-in` file's sha256, and the failed tasks).

## Writing the params

`-ask` chooses how:

- **`guide`** (the default) measures the guide the product ships for writing them,
  `deploy/_shared/search.md`. For each task, one chat request to `-ask-model` (default
  `anthropic/claude-haiku-5.5`) at temperature 0, at `-chat-endpoint` (OpenRouter's by default, with
  `OPENROUTER_API_KEY`). The system message says what to answer, then holds the guide as `deploy`
  installs it (its `{{OPENRECORD_SHARED}}` placeholder written `_shared`) and the concerns catalogue —
  every concern's id and description with its topics, as `openrecord concerns` and
  `openrecord concerns <id>` print them, since the model runs no command. The user message holds the
  task's `task` text and its `files`, and nothing else: the model never sees `governs`, `also`,
  `situation` or any record. It answers one JSON object,
  `{"context": "...", "questions": ["..."], "literal": ["..."]}` (one `` ```json `` fence around it is
  accepted): the context one non-blank line, 1 to 10 non-blank questions, 0 to 10 non-blank literal
  terms. An invalid answer is sent back once with what was wrong; a second invalid one, or a failed
  request, leaves the task without params: it is not measured, and the report, `-raw` and the record
  name it. A run where every task fails is an error.
- **`task`** is how the first recorded runs were made, kept so they can be reproduced: the task text is
  both `--context` and the one `--question`, and the literal terms are derived from it as
  `tools/embedbench` and `tools/reviewbench` derive them. No model is asked.

`-params <file>` writes every task's params, by task ID, with the mode and model that wrote them.
`-params-in <file>` reuses a file `-params` wrote with `-ask guide` instead of asking the model, so a
rerun compares the same inputs; every task of the run must be in it, valid. It needs `-ask guide`, and
the model recorded is the one the file names.

## Inputs

- `-store <dir>/.openrecord`: a fixture project built with `scripts/fixture.py` (`fixtures/README.md`).
  Only the store is copied; the copy has no `.git`, so code annotations are found by walking it, and a
  built fixture holds no code.
- `-tasks fixtures/shop/tasks`: the fixture's `tasks/` directory.
- `-cache <dir>`: the embedding vector cache (default `$TMPDIR/impactbench-cache`), keyed like the
  product's, so a second run embeds only what it has not seen.
- `-limit N` runs only the first N tasks by ID.
- `-ask guide|task`, `-ask-model`, `-chat-endpoint`, `-params`, `-params-in`: how the params are written
  ([Writing the params](#writing-the-params)).
- `OPENROUTER_API_KEY` from the environment. `OPENRECORD_EMBEDDINGS_ENDPOINT` and
  `OPENRECORD_JEV_ENDPOINT` redirect the product clients as they do in the product.

## Running it

```bash
MISE_GO_VERSION=1.26.11 scripts/fixture.py build shop --into /tmp/shop
go run ./tools/impactbench -store /tmp/shop/.openrecord -tasks fixtures/shop/tasks -dry
OPENROUTER_API_KEY=... go run ./tools/impactbench -store /tmp/shop/.openrecord \
  -tasks fixtures/shop/tasks -limit 4 -out /tmp/impact.md -raw /tmp/impact.json -params /tmp/params.json
# the same inputs again, without asking the model
OPENROUTER_API_KEY=... go run ./tools/impactbench -store /tmp/shop/.openrecord \
  -tasks fixtures/shop/tasks -limit 4 -params-in /tmp/params.json
```

`-dry` sends nothing: it runs the same impact and search with a flat embedder and a scorer that scores
nothing, and prints the grading and how many calls each kind would make, with roughly how many input
tokens (four characters a token). With `-ask guide` it asks no model: the asker's requests are counted,
one per task, with their whole prompt estimated, and the params are estimated as `-ask task`'s (or read
from `-params-in`). Impact's scope, and so the inside/outside split, is exact; what each
call served is a lower bound, since a real run also serves what Jev scores above 0.5.

## Recording a run

`-record <dir>` (for example `-record fixtures/shop/benchmarks/impact`) keeps a real run in a fixture's
benchmarks flow folder (`fixtures/README.md#benchmarks`) through `tools/benchhistory`, as
`tools/reviewbench` does (`tools/reviewbench/README.md#recording-a-run`): it writes
`<dir>/<YYYY-MM-DD>-impactbench.json` and appends one row to `<dir>/README.md`.

| Field | Holds |
| --- | --- |
| `queries` | `path` of the `tasks/` directory as given, its `fingerprint` (the same hash a query set gets, over the task files) and `count` of the tasks that ran. |
| `rule` | The product's serving rule, with `literal: guide` (`-ask guide`) or `literal: derived` (`-ask task`). |
| `models` | The embeddings and Jev models, and with `-ask guide` the `asker`'s. |
| `cost_usd` | The sum of the costs the responses reported, or `null` when none did. |
| `summary` | `overall` and `by_component`: the shares and per-task numbers of the report; `ask`: the mode, model, whether the params were reused (and the `-params-in` file's sha256), questions and literal terms per task, and the tasks that got no params. |
| `per_query` | Per task its ID, component and counts: questions, scope, inside and outside governs, served and found by each call, noise, governs found together and records handed. Never the task text, the params' text or a record path. |

`date`, `tool`, `flags`, `version`, `commit` and `dirty` are as in every recorded run; `flags` always
holds `-ask` and its mode, and `-params-in` with the first 12 characters of the file's sha256 when the
params were reused. `-record` with `-dry` is refused. The headline starts with how the params were
written (`ask guide (<model>)`, `ask guide (<model>, reused params <sha>)` or `ask task`), the questions
per task and how many tasks got none, then gives impact's share of inside governs with its served, scope and noise per
task, the search's share of outside governs, and the share of governs found together with the records
handed per task.

## Cost

A real run sends, per task, with `-ask guide` and no `-params-in` one chat request to the asker (two when
its first answer is invalid), one embeddings and one Jev call for the ranked impact (none when its files
name no record) and one of each for the search; the first call embeds what it ranks, and later calls send
only what the cache lacks. Read `-dry` first and try `-limit` before a full run. The unit tests use
local doubles and no network, and run with `scripts/check.sh fast`.
