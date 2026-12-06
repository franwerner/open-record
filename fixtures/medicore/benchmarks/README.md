# Benchmarks

One row per recorded run, newest last. A run's numbers compare only with runs that share its query set
fingerprint and its serving rule; the record of each run says both. Raw dumps are never kept here.

| Date | Tool | Version | Queries | Rule | Headline | Report |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-12-06 | embedbench -full | v0.7.1-175-g978f306 | f3d98983ebac | 10 hits, Jev > 0.5; literal: derived | whole R@3 0.62 MRR 0.54; qmd R@3 0.62 MRR 0.54; parts R@3 0.72 MRR 0.61; parts+context R@3 0.65 MRR 0.56; 75.1 served per query | [report](2026-12-06-embedbench.json) |
