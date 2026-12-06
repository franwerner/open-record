| Run | Value |
| --- | --- |
| tool | embedbench |
| commit | 96382c4 |
| queries | tools/embedbench/queries.json (3059dbccd5cb), 47 queries, unleveled |
| rule | qmd era: top 20 chunks as semantic hits, Jev > 0.2 |
| cost | US$ 0.0023 |
| note | First comparison of chunkings; the full-search measure saturated (33 records). |

# Embedding bench

Model `openai/text-embedding-3-small`; 33 records; 47 queries; 517 texts embedded this run (the rest from the cache); 47 Jev calls.

## Variants

- **whole** — the whole file as one chunk, as qmd embeds any file up to 3600 characters.
- **qmd** — qmd's generic markdown chunker, ported: 3600-character windows, 15% overlap, cuts scored by heading level.
- **parts** — the record's own structure: title and description, then one chunk per section and per scenario.
- **parts+context** — as parts, each chunk prefixed with the record's kind, title and section.

## Summary

Ranking records by their best chunk: recall@3, recall@5 and MRR. Semantic hits: the records among the top 20 chunks, as `search` takes them. Served: what the whole search serves (literal pass, Jev and the serving rule), when run with -full.

| Variant | Recall@3 | Recall@5 | MRR | Hit recall | Hits per query | Served recall | Served per query |
| --- | --- | --- | --- | --- | --- | --- | --- |
| whole | 0.46 | 0.63 | 0.58 | 0.96 | 20.0 | 1.00 | 27.1 |
| qmd | 0.56 | 0.70 | 0.63 | 0.94 | 17.6 | 1.00 | 26.4 |
| parts | 0.73 | 0.83 | 0.82 | 0.92 | 10.3 | 1.00 | 23.2 |
| parts+context | 0.70 | 0.82 | 0.80 | 0.86 | 8.0 | 1.00 | 22.7 |

## Head to head

Per query, on reciprocal rank: wins, losses and ties of the row against the column.

| | whole | qmd | parts | parts+context |
| --- | --- | --- | --- | --- |
| whole | | 4/9/34 | 2/23/22 | 3/21/23 |
| qmd | 9/4/34 | | 3/19/25 | 7/19/21 |
| parts | 23/2/22 | 19/3/25 | | 7/5/35 |
| parts+context | 21/3/23 | 19/7/21 | 5/7/35 | |

## Per query

The rank of each relevant record, in the order the query lists them; `-` is never ranked.

| Query | Source | whole | qmd | parts | parts+context |
| --- | --- | --- | --- | --- | --- |
| g01 | git:c2b80d2 | 1, 2 | 1, 2 | 1, 2 | 2, 1 |
| g02 | git:a40b2e2 | 2, 1 | 2, 1 | 2, 1 | 2, 1 |
| g03 | git:9da9734 | 1 | 1 | 1 | 1 |
| g04 | git:e69eaad | 4, 1 | 2, 1 | 1, 2 | 2, 1 |
| g05 | git:466b2cc | 1, 22, 14 | 1, 24, 10 | 1, 21, 6 | 1, 32, 12 |
| g06 | git:b2676a9 | 1, 5 | 1, 2 | 1, 5 | 1, 2 |
| g07 | git:8ddef26 | 2, 8 | 1, 6 | 1, 5 | 1, 2 |
| g08 | git:cfc40e1 | 1, 9, 14 | 1, 8, 12 | 1, 3, 14 | 1, 3, 12 |
| g09 | git:1b5e88c | 4, 15 | 4, 14 | 4, 7 | 6, 9 |
| g10 | git:c0c9d44 | 1, 4, 6 | 1, 5, 4 | 1, 2, 3 | 1, 2, 4 |
| g11 | git:c541fcf | 2 | 2 | 1 | 1 |
| g12 | git:dc0443b | 2, 3 | 3, 2 | 2, 3 | 2, 3 |
| g13 | git:3392643 | 7, 25, 18 | 9, 19, 8 | 3, 12, 2 | 2, 10, 4 |
| g14 | git:bf7cf26 | 3, 19 | 3, 12 | 1, 9 | 1, 12 |
| g15 | git:775d9a0 | 6, 5 | 6, 1 | 4, 3 | 4, 2 |
| g16 | git:f36660c | 3, 5 | 4, 1 | 3, 1 | 2, 3 |
| g17 | git:5642603 | 1 | 1 | 1 | 1 |
| g18 | git:79cf11d | 1 | 1 | 1 | 1 |
| g19 | git:b52d9e7 | 6, 23, 31 | 3, 24, 30 | 3, 7, 29 | 6, 8, 32 |
| g20 | git:68c9ae6 | 6, 4 | 6, 3 | 5, 2 | 1, 3 |
| g21 | git:ed4e5c0 | 1 | 1 | 1 | 1 |
| g22 | git:0b6a2da | 6 | 3 | 3 | 4 |
| g23 | git:d330a78 | 1 | 1 | 1 | 1 |
| g24 | git:9eadfbb | 2, 5 | 2, 5 | 1, 3 | 7, 4 |
| g25 | git:128801c | 1 | 1 | 1 | 1 |
| g26 | git:ca7e0d5 | 1 | 1 | 1 | 1 |
| g27 | git:d71699f | 7, 9 | 8, 11 | 2, 1 | 1, 2 |
| g28 | git:59bfd19 | 3, 1 | 3, 1 | 4, 1 | 4, 1 |
| g29 | git:a30e4c9 | 2, 1, 10 | 2, 1, 9 | 3, 2, 14 | 3, 1, 20 |
| g30 | git:70ebcfe | 1, 2 | 1, 2 | 1, 2 | 1, 2 |
| g31 | git:c44fd99 | 7, 14, 1 | 2, 15, 3 | 1, 11, 2 | 1, 8, 3 |
| g32 | git:0c5b090 | 1, 9 | 1, 9 | 1, 2 | 1, 2 |
| h01 | manual | 4, 22, 16 | 4, 24, 10 | 4, 3, 7 | 4, 3, 5 |
| h02 | manual | 17, 4 | 9, 4 | 15, 31 | 5, 26 |
| h03 | manual | 10, 16 | 4, 18 | 1, 12 | 1, 12 |
| h04 | manual | 4, 14 | 4, 8 | 4, 9 | 10, 2 |
| h05 | manual | 4 | 4 | 1 | 1 |
| h06 | manual | 2, 3 | 2, 3 | 1, 3 | 1, 3 |
| h07 | manual | 3, 17 | 3, 20 | 1, 5 | 1, 5 |
| h08 | manual | 5, 20 | 3, 22 | 1, 20 | 1, 26 |
| h09 | manual | 2, 8 | 2, 3 | 1, 2 | 4, 1 |
| h10 | manual | 5, 7 | 6, 5 | 3, 2 | 2, 3 |
| h11 | manual | 17, 23, 10 | 21, 16, 6 | 13, 10, 1 | 9, 16, 4 |
| h12 | manual | 4 | 4 | 1 | 1 |
| h13 | manual | 6, 7 | 6, 9 | 1, 2 | 1, 2 |
| h14 | manual | 16, 13, 12 | 18, 15, 14 | 19, 21, 11 | 16, 18, 12 |
| h15 | manual | 1 | 1 | 1 | 1 |
