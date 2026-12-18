# reviewbench

A development tool, never shipped: it measures how well an agent reviews what `openrecord search`
serves when it sees, of every served record, only its chunk closest to the query — as the product
serves it — and how long and how many tokens the calls of one search take. Nothing in the product
changes; it calls the product's own `search.Run`, embeddings client and Jev client.

Earlier runs compared that view with three others — the whole body (`full`), the one-line hint
(`line`) and a passage DeepSeek named by line range (`llm`) — and the product chose the chunk
(`docs/rationale/search-needs-embeddings-and-jev.md`). The tool no longer runs the other three; their
recorded runs stay in `evals/fixtures/*/benchmarks/*/`.

## What it measures

For every fixture query (the prompt is both `--context` and the one `--question`; the literal terms are derived
from it as `evals/tools/embedbench` does):

1. **Search, timed.** The real `search.Run` over a copy of the store, with the embeddings and Jev clients
   metered: wall time of each, texts sent over the network (the rest come from the cache), and the
   tokens and cost the responses report; plus the whole search's time.
2. **The chunk view of every served record**: its path, title and description, and its chunk closest
   to the query by cosine (`search.Chunks`, `search.RankRecords`), whole. No LLM.
3. **A review.** `anthropic/claude-haiku-5.5`, at temperature 0, plays the agent: given the task and
   the served records in that view, it answers the paths that govern or contradict the task.

The report gives, overall and by level (ambiguous, medium, concrete): the share of queries whose target
the reviewer named (and the share where search served it at all, the ceiling), the extra paths per
query — named records that are neither the target nor in the query file's `also` — the reviewer's input
tokens per query and its cost; and the median and p90 per query of the embeddings, Jev and
whole-search times, with the requests, tokens and cost of every call kind (embeddings, Jev, reviewer)
across the run. `-raw` writes every per-query number and the paths each review returned.

## Inputs

- `-store <dir>/.openrecord`: a fixture project built with `evals/harness/fixture.py` (`evals/fixtures/README.md`).
- `-queries evals/fixtures/shop/queries`: the fixture's `queries/` directory (`evals/fixtures/README.md#queries`).
- `-cache <dir>`: the embedding vector cache (default `$TMPDIR/reviewbench-cache`), keyed like the
  product's, so a second run embeds only the queries it has not seen.
- `-concurrency N` (default 8) chat calls in flight; `-limit N` runs only the first N queries by ID.
- `-review-model` and `-chat-endpoint` change the reviewer model and the OpenAI-compatible chat
  endpoint (default `https://openrouter.ai/api/v1/chat/completions`; http only to loopback).
- `OPENROUTER_API_KEY` from the environment. `OPENRECORD_EMBEDDINGS_ENDPOINT` and
  `OPENRECORD_JEV_ENDPOINT` redirect the product clients as they do in the product.

## Running it

```bash
MISE_GO_VERSION=1.26.11 evals/harness/fixture.py build shop --into /tmp/shop
go run ./evals/tools/reviewbench -store /tmp/shop/.openrecord -queries evals/fixtures/shop/queries -dry
OPENROUTER_API_KEY=... go run ./evals/tools/reviewbench -store /tmp/shop/.openrecord \
  -queries evals/fixtures/shop/queries -limit 6 -out /tmp/review.md -raw /tmp/review.json
```

`-dry` sends nothing: it runs the search with a flat embedder and a scorer that scores nothing, and
prints how many calls each kind would make and roughly how many input tokens (four characters a token).
Its served count is a lower bound, since a real run also serves what Jev scores above 0.5, and the
review is estimated with each record's average chunk.

## Recording a run

`-record <dir>` (for example `-record evals/fixtures/shop/benchmarks/search`) keeps a real run in a fixture's
benchmarks flow folder (`evals/fixtures/README.md#benchmarks`). It writes `<dir>/<YYYY-MM-DD>-reviewbench.json`, adding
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
| `rule` | The product's serving rule, from `internal/search`: `semantic_hits`, `jev_threshold` and `literal` (`derived` or `none`, from `-literal`). |
| `models` | The embeddings, Jev and reviewer models. Records of runs that compared four views also name the `excerpt` model. |
| `cost_usd` | The sum of the costs the responses reported, or `null` when none did. |
| `summary` | How often search served the target; under `modes` and `by_level`, keyed by the view (`chunk`), the target found, target served, extra paths and paths per query, reviewer tokens per query, reviewer cost and failed answers, overall and per level. Records of runs that compared four views carry a key for each. |
| `per_query` | Per query its ID, level, whether search served the target and how many records, and, keyed by the view, whether the reviewer found it and its input tokens. Never a prompt or a record's text. |

`-record` with `-dry` is refused: a dry run sends nothing, so it has nothing to record.

The headline is the share of queries whose target search served, and the share the reviewer found with its input tokens per query.

## Cost

A real run sends, per query, one embeddings request and one Jev call (as `openrecord search` does), and one
reviewer call; the served records' chunks are embedded again for the view, but the cache the search
just filled answers them. Read `-dry` first and try `-limit` before a full run. The unit tests use local doubles and no network, and
run with `scripts/check.sh fast`.
