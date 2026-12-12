# Benchmarks

One row per recorded run, newest last. A run's numbers compare only with runs that share its query set
fingerprint and its serving rule; the record of each run says both. Raw dumps are never kept here.

| Date | Tool | Version | Queries | Rule | Headline | Report |
| --- | --- | --- | --- | --- | --- | --- |
| 2026-12-12 | impactbench | v0.7.1-202-g85828b3 | 39772c527cff | 10 hits, Jev > 0.5; literal: derived | impact served 92% of inside governs (13.3 of 27.5 records per task, 7.8 noise); search served 60% of outside governs; together 83% of governs, 36.0 records per task | [report](2026-12-12-impactbench.json) |
| 2026-12-12 | impactbench -ask guide | v0.7.1-207-g354afd9 | 39772c527cff | 10 hits, Jev > 0.5; literal: guide | ask guide (anthropic/claude-haiku-5.5), 5.2 questions per task: impact served 94% of inside governs (15.6 of 27.5 records per task, 9.8 noise); search served 83% of outside governs; together 91% of governs, 42.5 records per task | [report](2026-12-12-impactbench-2.json) |
| 2026-12-12 | impactbench -ask guide -params-in 2b07507f0dbe | v0.7.1-209-g10d9258 | 39772c527cff | 10 hits, Jev > 0.5; literal: guide | ask guide (anthropic/claude-haiku-5.5, reused params 2b07507f0dbe), 5.2 questions per task: impact served 93% of inside governs (19.5 of 47.0 records per task, 12.7 noise); search served 77% of outside governs; together 91% of governs, 42.0 records per task | [report](2026-12-12-impactbench-3.json) |
