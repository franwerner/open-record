# Benchmarks

One row per recorded run, newest last. A run's numbers compare only with runs that share its query set
fingerprint and its serving rule; the record of each run says both. Raw dumps are never kept here.

| Date | Tool | Version | Queries | Rule | Headline | Report |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-12-06 | embedbench -full | v0.7.1-175-g978f306 | f3d98983ebac | 10 hits, Jev > 0.5; literal: derived | whole R@3 0.62 MRR 0.54; qmd R@3 0.62 MRR 0.54; parts R@3 0.72 MRR 0.61; parts+context R@3 0.65 MRR 0.56; 75.1 served per query | [report](2026-12-06-embedbench.json) |
| 2026-12-06 | reviewbench -literal none | v0.7.1-176-gaa21074 | f3d98983ebac | 10 hits, Jev > 0.5; literal: none | target served 98%; found full 97% (9199 tokens), line 96% (2003 tokens), chunk 97% (3513 tokens), llm 96% (2983 tokens) | [report](2026-12-06-reviewbench.json) |
| 2026-12-06 | sessionbench | v0.7.1-179-gfe3bcc6 | f3d98983ebac | 10 hits, Jev > 0.5; literal: agent | target found 100% of 30 sessions; ambiguous 100%; medium 100%; concrete 100%; 0.3 searches and 13.0 turns per session | [report](2026-12-06-sessionbench.json) |
| 2026-12-06 | sessionbench -framing question | v0.7.1-182-gbbd759c | f3d98983ebac | 10 hits, Jev > 0.5; literal: agent | target found 97% of 30 sessions; ambiguous 90%; medium 100%; concrete 100%; 1.2 searches and 9.7 turns per session | [report](2026-12-06-sessionbench-2.json) |
| 2026-12-06 | sessionbench -framing question | v0.7.1-184-gec3a1bf | f3d98983ebac | 10 hits, Jev > 0.5; literal: agent | target found 97% of 30 sessions; ambiguous 90%; medium 100%; concrete 100%; 1.2 searches and 8.9 turns per session | [report](2026-12-06-sessionbench-3.json) |
