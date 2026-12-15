# Rationale

<!-- summary: Index of the rationale: why openrecord itself is designed the way it is. -->

These pages explain why openrecord itself is designed the way it is: the problem behind each choice,
the alternatives that were rejected, and what the choice costs. They are documentation of the tool, not
openrecord decision records — a project's own decision records live in its `.openrecord/decisions/`
store and follow the format described in [the decision record reference](../reference/record-decision.md).

For what a person or an agent does with openrecord, read [the flows](../flows/). For exact commands,
flags and file formats, read [the reference](../reference/README.md).

| File | Question it answers |
| --- | --- |
| [a-framework-that-never-decides.md](a-framework-that-never-decides.md) | Why is openrecord a framework of documentation and agentic processes, and why does it never decide anything itself? |
| [a-filter-model-in-impact.md](a-filter-model-in-impact.md) | Why does `impact --for-review` hand the whole scope minus what a filter model finds clearly unrelated, with no top-N, and why does the model never select what governs? |
| [two-kinds-of-record.md](two-kinds-of-record.md) | Why are there exactly two kinds of record, decisions and capability specs, and why are they shaped differently? |
| [finding-and-splitting-the-store.md](finding-and-splitting-the-store.md) | Why is the store found by walking up, and why is it split into a versioned part and a local part? |
| [integrity-hashes.md](integrity-hashes.md) | Why does every record and JSON file carry a hash, and why do writers refuse instead of re-stamping? |
| [checks-and-sandbox-registries.md](checks-and-sandbox-registries.md) | Why do checks and sandboxes live in registries of their own, outside the records? |
| [annotations-are-comments.md](annotations-are-comments.md) | Why is the link from a record to the code that verifies it a comment in that code? |
| [compliance-is-computed.md](compliance-is-computed.md) | Why is compliance a history of events with a computed state, written only by runs? |
| [components-follow-directories.md](components-follow-directories.md) | Why does a component follow a real boundary and never a feature, and why do the rules every part stands on go in a root over `.`? |
| [runs.md](runs.md) | Why does implementation go through runs, and why does a task freeze the store while it is in progress? |
| [the-guard-blocks-agents.md](the-guard-blocks-agents.md) | Why does openrecord block an agent's writes but only detect a person's? |
| [reads-go-through-openrecord.md](reads-go-through-openrecord.md) | Why does an agent read a record only after an openrecord command handed it the path? |
| [search-needs-embeddings-and-jev.md](search-needs-embeddings-and-jev.md) | Why does `search` embed records itself and ask Jev, with no degraded mode? Why does it search the whole store unless `--for` narrows it, why is there no `grep`, and why is `--question` repeatable while `--context` is one line? |
| [ask-is-separate-from-consult.md](ask-is-separate-from-consult.md) | Why is answering a question about the records a skill of its own, apart from consulting before a change? |
| [layered-by-feature.md](layered-by-feature.md) | Why is the code split by feature, with interfaces only for the outside world? |
| [catalogues-ship-in-the-binary.md](catalogues-ship-in-the-binary.md) | Why are the concerns and verification catalogues structured data inside the binary, queried one level at a time? |
| [deploy-remembers-what-it-wrote.md](deploy-remembers-what-it-wrote.md) | Why does `deploy` keep a manifest, trust it only inside the target, and follow symlinks? |
