# Glossary

<!-- summary: The shared vocabulary: one term per concept, its Spanish name in conversation, and the words not to use for it. -->

One name per concept, used the same way in the docs, in conversation and in diagram nodes. "In
conversation" is the name used when talking in Spanish. A word under "Avoid" names the same concept and
is not used for it; `tools/docsindex` fails when a doc uses one. The detail behind each term is in the
document under "Explained in".

## Actors

Who acts in a flow.

| Term | In conversation | Meaning | Avoid | Explained in |
| --- | --- | --- | --- | --- |
| the person | la persona | The human who decides: answers gaps, accepts records, settles contradictions. openrecord detects their edits, never blocks them. | "the human" | [the-guard-blocks-agents](rationale/the-guard-blocks-agents.md) |
| agent | agente | Any AI agent working in a project: the orchestrator or a subagent. Reads records only once a command hands them over, writes the store only through the binary. | "host agent", "AI assistant" | [a-framework-that-never-decides](rationale/a-framework-that-never-decides.md) |
| orchestrator | orquestador | The agent of the session the person talks to, here the Claude Code session; it may launch subagents. | "main agent", "parent agent" | [cli-claude-code](reference/cli-claude-code.md#deploy) |
| subagent | subagente | An agent the orchestrator launches; openrecord ships four (`openrecord-explorer`, `-designer`, `-coder`, `-verifier`). Shares the orchestrator's session. | "sub-agent", "child agent" | [cli-claude-code](reference/cli-claude-code.md#deploy) |
| session | sesión | One Claude Code conversation. The guard keeps state per session (photo, grants). A session is not a run. | — | [runs](rationale/runs.md) |
| the binary | el binario | The `openrecord` CLI. Validates before every write, enforces the process, never judges. | — | [a-framework-that-never-decides](rationale/a-framework-that-never-decides.md) |
| Jev | Jev | The ranking model `search` asks: scores each record's title and description against the context line. Never sees bodies, never decides. | "reranker" | [search-needs-embeddings-and-jev](rationale/search-needs-embeddings-and-jev.md) |
| embeddings | embeddings | The embeddings model of the meaning pass of `search`; vectors are cached in `.embeddings/`. | — | [search-needs-embeddings-and-jev](rationale/search-needs-embeddings-and-jev.md) |
| reviewer | revisor | The Claude Code session `impact --for-review` opens to review a task's records: no tools, nothing read but the task and the records, ended when it answers. Not a subagent: the binary opens it, and it has its own session. | "filter model", "judge model" | [a-reviewer-session-in-impact](rationale/a-reviewer-session-in-impact.md) |

## Store objects

What lives in `.openrecord/`.

| Term | In conversation | Meaning | Avoid | Explained in |
| --- | --- | --- | --- | --- |
| store | store | The `.openrecord/` directory: a versioned part that travels with the code, and a git-ignored part in the main checkout. | — | [finding-and-splitting-the-store](rationale/finding-and-splitting-the-store.md) |
| record | record | A durable Markdown file with frontmatter: a decision record or a capability spec, `accepted` or `pending`. | — | [two-kinds-of-record](rationale/two-kinds-of-record.md) |
| decision record | decisión | What was chosen and why, filed under a component and a concern. | — | [record-decision](reference/record-decision.md) |
| capability spec | spec | What the system does, as someone who only uses the product would notice; checkable through scenarios. | — | [record-spec](reference/record-spec.md) |
| component | componente | A declared surface: a set of repository directories. A file belongs to the component with the longest matching path. | — | [store-layout](reference/store-layout.md#components-json) |
| concern | concern | The second folder level of a decision (`security`, `data`, …). | — | [record-decision](reference/record-decision.md#where-it-lives) |
| level | nivel | Any folder under `decisions/` or `specs/`; each has an `INDEX.md` saying when to descend into it. | — | [cli-store](reference/cli-store.md#level-add) |
| actor | actor | An entry of `actors.json`: who starts a flow or process from outside the system (`human`, `external-system`, `time`). | — | [store-layout](reference/store-layout.md#actors-json) |
| coordinate | coordenada | A path inside `.openrecord/` starting at `decisions` or `specs`. | — | [cli-store](reference/cli-store.md#coordinates) |
| scenario | escenario | A given/when/then section of a spec; its slug is the anchor annotations point at. | — | [record-spec](reference/record-spec.md#anchors) |
| annotation | anotación | An `@record:` comment in code naming the record it verifies. Found by scanning, never stored. | — | [annotations-are-comments](rationale/annotations-are-comments.md) |
| grant | grant | A record path handed to a session by a command; the guard lets an agent read only granted records. | — | [reads-go-through-openrecord](rationale/reads-go-through-openrecord.md) |
| compliance | compliance | Per record, the history of times code was compared against it, with a computed state. | — | [compliance-is-computed](rationale/compliance-is-computed.md) |
| hash | hash | The integrity stamp the binary writes: `body-hash` on a record, `hash` on a JSON file. A mismatch means a hand-edit. | — | [integrity-hashes](rationale/integrity-hashes.md) |

## Work process

How code changes under openrecord.

| Term | In conversation | Meaning | Avoid | Explained in |
| --- | --- | --- | --- | --- |
| run | run | A unit of work, not a session: scope, plan, tasks and gaps, in its own worktree. | — | [runs](rationale/runs.md) |
| roadmap | roadmap | Accepted records whose code is not yet known to satisfy them, ordered in waves. | — | [implement-under-a-run](flows/implement-under-a-run.md) |
| plan | plan | Computed once at `run start`: every record in scope with its compliance, checks and scenarios. | — | [store-layout](reference/store-layout.md#plan-json) |
| task | tarea | A step of a run; code edits are allowed only while one is in progress. | — | [implement-under-a-run](flows/implement-under-a-run.md) |
| gap | gap | A question only the person can answer (`missing`, `pending`, `contradicts`); it blocks tasks. | — | [cli-run](reference/cli-run.md#run-gap-add) |
| worktree | worktree | The git worktree a run works in. | — | [runs](rationale/runs.md) |
| main checkout | checkout principal | Where the person works; holds the git-ignored part of the store. The guard denies agent code edits there. | — | [reference README](reference/README.md#the-repository) |
| photo | foto | The state of the repository at session start: `HEAD` and every changed file. Per session. | — | [cli-claude-code](reference/cli-claude-code.md#run-guard-start) |
| snapshot | snapshot | The changed files at `run task start`, to tell what a task touched. Per task. | — | [cli-run](reference/cli-run.md) |
| finding | finding | The one JSON error or warning shape: `code`, `severity`, `message`, `path`. | — | [reference README](reference/README.md#principles) |

## Commands and mechanisms

| Term | In conversation | Meaning | Avoid | Explained in |
| --- | --- | --- | --- | --- |
| guard | guard | What `protect` installs in Claude Code: deny rules, the OS sandbox and hooks. Blocks agents only. | — | [guard-a-session](flows/guard-a-session.md) |
| skill | skill | One of the instructions openrecord ships (`openrecord-consult`, `-ask`, …), each with its own trigger. | — | [set-up-a-project](flows/set-up-a-project.md) |
| shared file | archivo compartido | Guidance several skills and subagents read, deployed under `_shared/`. | — | [cli-claude-code](reference/cli-claude-code.md#deploy) |
| search | search | Ranks every record in scope against a context line and its questions, stores the search; its review grants what it marks `governs` or `contradicts`. With a ranked `impact` and `impact --for-review`, one of the commands that call models. | — | [cli-find](reference/cli-find.md#search) |
| question | pregunta | One `--question` of `search` or a ranked `impact`: asked of the records' text, in the words a rule would use. Several per search, one per concern the change touches. | "semantic query" | [search-needs-embeddings-and-jev](rationale/search-needs-embeddings-and-jev.md#questions) |
| served | servido | A record `search` returns; every other record in scope is discarded. Each carries its best part. | — | [cli-find](reference/cli-find.md#search-serving-rule) |
| review | review | Marking each served record of a stored search as `governs`, `contradicts` or `unrelated`, one record per mark, each with a one-line reason; a `governs` or `contradicts` mark grants the record to the search's session. | — | [find-what-governs-a-change](flows/find-what-governs-a-change.md) |
| impact | impact | A record's declared neighbourhood, or every record that governs a set of files; it lists them and grants none. Given a task, it ranks those records as `search` does, which the agent then reviews, or with `--for-review` has the reviewer review them and grants what it hands over. | — | [cli-find](reference/cli-find.md#impact) |
| validate | validate | Structural checks over the store; never checks that a record is true. | — | [check-a-record-is-still-true](flows/check-a-record-is-still-true.md) |
| check | check | A deterministic command in `checks.json`, run by `check run` and `run task done`. | — | [checks-and-sandbox-registries](rationale/checks-and-sandbox-registries.md) |
| sandbox | sandbox | A lifecycle in `sandbox.json`: bring up a local stand-in of the system, exercise it, tear it down. | — | [checks-and-sandbox-registries](rationale/checks-and-sandbox-registries.md) |
| concerns catalogue | catálogo de concerns | Data in the binary: the concerns and the topics worth deciding under each. | — | [catalogues-ship-in-the-binary](rationale/catalogues-ship-in-the-binary.md) |
| verification catalogue | catálogo de verificación | Data in the binary: what each kind of record must contain to be verifiable. | — | [catalogues-ship-in-the-binary](rationale/catalogues-ship-in-the-binary.md) |

## Words with more than one meaning

These words are used for more than one concept today. Qualify them when the context does not say which.

| Word | Meanings | Say instead |
| --- | --- | --- |
| actor | an `actors.json` entry; a writer the guard defends against | "the person" or "agent" for writers |
| sandbox | the `sandbox.json` lifecycle; the OS sandbox the guard uses | "OS sandbox" for the guard's |
| check | a `checks.json` command; `validate`'s structural rules | "structural rule" for `validate`'s |
| pending | record status; task state; gap kind | name the thing: "pending record", "pending task" |
| task | a run's task; the work described to `search --context` | "context line" for `search` |
| user | the person (Claude Code user settings); a product end-user | "the person" or "end-user" |
