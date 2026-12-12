# Shopfront benchmarks

One row per recorded run, newest last. A run's numbers compare only with runs that share its query set
fingerprint and its serving rule; the report of each run says both. Raw dumps are never kept here.

| Date | Tool | Commit | Queries | Rule | Headline | Report |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-12-06 | embedbench | 8e10392 | 7714ee8c5162 | top 20 chunks, Jev > 0.2 | R@3 whole 0.73, qmd 0.73, parts 0.83; ambiguous 0.43 → 0.72 | [report](2026-12-06-embedbench.json) |
| 2026-12-06 | embedbench -full | 3cd6bf9 | 7714ee8c5162 | 20 hits, Jev > 0.2 | 68 served per search: 16 Jev only, 33 literal only, 12 semantic only, 8 both | [report](2026-12-06-embedbench-served.json) |
| 2026-12-06 | reviewbench -literal none | 72cfb4a | 7714ee8c5162 | 10 hits, Jev > 0.5 | target served 99%; found 99% from full records (13,181 tokens) and from the best chunk (3,542) | [report](2026-12-06-reviewbench.json) |
| 2026-12-07 | sessionbench -framing question | v0.7.1-185-g4d7a325-dirty | 7714ee8c5162 | 10 hits, Jev > 0.5; literal: agent | target found 100% of 30 sessions; ambiguous 100%; medium 100%; concrete 100%; 1.0 searches and 7.5 turns per session | [report](2026-12-07-sessionbench.json) |
| 2026-12-07 | sessionbench | v0.7.1-185-g4d7a325-dirty | 7714ee8c5162 | 10 hits, Jev > 0.5; literal: agent | target found 100% of 30 sessions; ambiguous 100%; medium 100%; concrete 100%; 1.1 searches and 12.6 turns per session | [report](2026-12-07-sessionbench-2.json) |
| 2026-12-07 | sessionbench -framing question | v0.7.1-194-g415bbb8 | 7714ee8c5162 | 10 hits, Jev > 0.5; literal: agent | target found 100% of 30 sessions; ambiguous 100%; medium 100%; concrete 100%; 1.1 searches and 9.3 turns per session | [report](2026-12-07-sessionbench-3.json) |
| 2026-12-07 | sessionbench | v0.7.1-195-gb04e93a-dirty | 7714ee8c5162 | 10 hits, Jev > 0.5; literal: agent | target found 100% of 30 sessions; ambiguous 100%; medium 100%; concrete 100%; 1.1 searches and 10.7 turns per session | [report](2026-12-07-sessionbench-4.json) |
