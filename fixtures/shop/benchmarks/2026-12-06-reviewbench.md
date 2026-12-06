| Run | Value |
| --- | --- |
| tool | reviewbench -literal none |
| commit | 72cfb4a |
| queries | fixtures/shop/queries (1a502b06bc6d), 60 records × 3 levels |
| rule | 10 semantic hits, Jev > 0.5; literal pass neutralised |
| cost | ~US$ 1.29 |
| note | Reviewer reading full records, one line, the best chunk or a DeepSeek excerpt; chose the best chunk. |

# Review bench

199 records; 180 queries; search served 2849 records in all, 15.8 per query, and the target in 99% of them. Excerpts by `deepseek/deepseek-v3.2`; the reviewer is `anthropic/claude-haiku-5.5` at temperature 0.

## Modes

Every served record always shows its path, title and description; the mode adds:

- **full** — the whole record body.
- **line** — the one-line hint search returns today (`semantic.text`, `literal.text`), or nothing.
- **chunk** — the record's chunk closest to the query by cosine, whole; no LLM.
- **llm** — the passage DeepSeek names by line range, quoted verbatim from the body, or nothing.

## By mode

Target found: the reviewer named the query's target among the records that govern or contradict the task; target served is its ceiling. Extra paths: named records that are neither the target nor in the query file's `also`. Cost per query adds, for `llm`, DeepSeek's excerpts of every served record.

| Mode | Target found | Target served | Extra paths per query | Paths per query | Reviewer input tokens per query | Reviewer cost (US$) | Cost per query (US$) | Failed answers |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| full | 99% | 99% | 1.31 | 4.16 | 13181 | 0.2958 | 0.00164 | 0 |
| line | 97% | 99% | 1.26 | 3.81 | 1333 | 0.0723 | 0.00040 | 0 |
| chunk | 99% | 99% | 1.43 | 4.23 | 3542 | 0.1188 | 0.00066 | 0 |
| llm | 98% | 99% | 1.48 | 4.30 | 2844 | 0.1057 | 0.00402 | 0 |

## By level

| Mode | Level | Queries | Target found | Extra paths per query | Reviewer input tokens per query |
| --- | --- | --- | --- | --- | --- |
| full | ambiguous | 60 | 97% | 1.32 | 15272 |
| full | medium | 60 | 100% | 1.42 | 12203 |
| full | concrete | 60 | 100% | 1.20 | 12069 |
| line | ambiguous | 60 | 92% | 1.15 | 1464 |
| line | medium | 60 | 100% | 1.37 | 1248 |
| line | concrete | 60 | 100% | 1.25 | 1287 |
| chunk | ambiguous | 60 | 97% | 1.22 | 3666 |
| chunk | medium | 60 | 100% | 1.43 | 3449 |
| chunk | concrete | 60 | 100% | 1.63 | 3511 |
| llm | ambiguous | 60 | 95% | 1.67 | 3578 |
| llm | medium | 60 | 100% | 1.42 | 2671 |
| llm | concrete | 60 | 100% | 1.35 | 2283 |

## DeepSeek's excerpts

2849 calls: 100% usable (a line range or nothing), 32% of them naming nothing relevant, 0 failed after retries; an unusable answer shows no excerpt.

## Cost and time of a search

Wall time per query, in seconds. The embeddings time includes the first search embedding the whole store; later searches send only what the cache lacks. DeepSeek's excerpts are one call per served record: the sum is their time one after another, the slowest their time all at once.

| Step | Median | p90 |
| --- | --- | --- |
| Embeddings | 0.02 | 0.02 |
| Jev | 0.42 | 0.45 |
| Whole search | 0.46 | 0.49 |
| DeepSeek excerpts, sum | 24.50 | 44.87 |
| DeepSeek excerpts, slowest | 2.51 | 3.28 |

Tokens and cost of every call kind across the run, as the responses report them (`-` when none reported any).

| Call kind | Requests | Input tokens | Output tokens | Cost (US$) |
| --- | --- | --- | --- | --- |
| Embeddings | 0 | 0 | 0 | - |
| Jev | 180 | 0 | 0 | 0.0763 |
| DeepSeek excerpts | 2849 | 2194296 | 36287 | 0.6171 |
| Reviewer, full | 180 | 2372621 | 117139 | 0.2958 |
| Reviewer, line | 180 | 239932 | 96645 | 0.0723 |
| Reviewer, chunk | 180 | 637619 | 110053 | 0.1188 |
| Reviewer, llm | 180 | 511907 | 109044 | 0.1057 |
