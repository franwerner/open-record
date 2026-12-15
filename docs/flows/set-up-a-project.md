# Set up a project

<!-- summary: Setting up a project once: install, declare components and actors, make search usable, deploy and protect. -->

You are in this flow once per project, before anyone writes a record: openrecord is installed, the
project's surfaces are declared, search is made usable, and the agent working in the project receives
the skills and the write guard that ride inside the binary. Nothing here writes a record; it prepares
the place records go and the tools that read them.

## Flow

```mermaid
flowchart TD
    I["Install the openrecord binary"] --> C["component add: declare the first surface — this creates the store"]
    C --> C2["component add: one per surface the project has"]
    C2 --> A{"Will a flow or a process name who starts it?"}
    A --> |"Yes"| AA["actor add: declare who can start it"]
    A --> |"Not yet"| L
    AA --> L["level add: create the concern and spec-type folders records will be filed in"]
    L --> W{"Does a fresh checkout need preparing before checks can run?"}
    W --> |"Yes"| WP["workspace prepare add: declare each preparation command"]
    W --> |"No"| S
    WP --> S["embeddings status and jev status: make search usable"]
    S --> D["deploy: install the skills, subagents and shared files"]
    D --> P["protect: install this project's write guard"]
    P --> F{"Is there code but no records yet?"}
    F --> |"Empty project"| ON["openrecord-onboard: fill the store by asking the person"]
    F --> |"Existing code"| MI["openrecord-mine: reconstruct candidate records for a person to confirm"]
```

### 1. Install openrecord

A person installs the binary on their machine. The installer puts it on the `PATH` and installs
nothing else. Search also needs an OpenRouter key in the environment, for the two models it calls.
Exact options: [`version`](../reference/cli-store.md#version),
[Installing](../reference/README.md#install).

### 2. Declare the surfaces (`component add`)

The project decides, with its agent, what its surfaces are — `api`, `web`, `cli`, a `root` for the
whole repository — and declares each one with the directories it owns, a title, and a description of
when a reader should descend into it. openrecord never proposes names: the names become the
vocabulary every later search and scope is expressed in.

A component follows a real boundary: a part that ships on its own and is reached only through a
contract, such as an app or a service. A monolith is one component, modular or not, and its modules are
groups below each concern. With several components, the rules every part stands on go in a `root` over
`.`, so `impact` reaches them from any file. The agent follows the shipped guide for this ([why](../rationale/components-follow-directories.md)).

There is no separate initialisation step. The **first** component declared creates the store itself,
with its folder for that component's decisions. Each later one adds its own folder.

A file belongs to exactly one surface: the one whose declared directory is the longest match for its
path. Ask `component owners` at any time to see which surface owns a path. A surface can be reworded
later (`component edit`) and removed only while nothing is filed under it or names it
(`component remove`). Exact syntax: [`component add`](../reference/cli-store.md#component-add),
[`component owners`](../reference/cli-store.md#component-owners).

### 3. Declare actors, when something needs one (`actor add`)

An actor is who starts something from outside the system — a person, an external system, or time. A
project needs none until a `flow` or `process` spec has to say who starts it, or a record mentions one
by name. At that point it declares the actor, with a description and the words prose usually uses for
it. An actor cannot be removed, or changed in a way that would break a spec, while a record still
names it. Exact syntax: [`actor add`](../reference/cli-store.md#actor-add).

### 4. Create the levels records are filed in (`level add`)

Decisions are filed under a component, then a concern (`security`, `data`, `structure`…), then
optionally one subgroup. Specs are filed under one of five types (`flow`, `rule`, `lifecycle`,
`process`, `quality`). Every folder carries a title and a description saying when to descend into it,
so a folder cannot appear by accident: `level add` creates it with that prose. A concern the shipped
catalogue knows and a spec type both come with a default description; anything else — every subgroup
included — needs one written for it. The catalogue is browsable at any time (`concerns`). Exact
syntax: [`level add`](../reference/cli-store.md#level-add),
[`concerns`](../reference/cli-store.md#concerns).

### 5. Declare how a fresh checkout is prepared (`workspace prepare add`)

Every run works in a fresh git worktree that carries only what git versions — no installed
dependencies, no generated files. If the project's checks need any of that, the project declares the
commands that rebuild it, in order, and every run start executes them in its new worktree. A project
that needs nothing declares nothing. Exact syntax:
[`workspace prepare add`](../reference/cli-run.md#workspace-prepare-add).

### 6. Make search usable (`embeddings status`, `jev status`)

`search` has no degraded mode: it needs a reachable embeddings model for its meaning pass and a
reachable ranking model, both through the one OpenRouter key. There is nothing to index: the first
search embeds what it needs and keeps the vectors for the next. The person (or the
`openrecord-setup-search` skill) sets the key, in the environment or the project's own git-ignored
environment file, and a status command for each model says whether the key is there, whether the model
answers, and what is wrong when it does not. Exact syntax:
[`embeddings status`](../reference/cli-find.md#embeddings-status),
[`jev status`](../reference/cli-find.md#jev-status).

### 7. Give the agent its skills (`deploy`)

The skills and subagents openrecord ships ride inside the binary. `deploy` writes them into a Claude
Code configuration directory — the user's own by default, or one project's — together with the shared
files several of them read. It remembers what it wrote, so a later deploy updates its own files,
removes the ones a newer build no longer ships, and keeps anything a person edited locally. Its record of
past deploys can never send it outside the directory it was given; a symlink a person put inside that
directory is followed, as their own setup intends. Exact
syntax: [`deploy`](../reference/cli-claude-code.md#deploy).

The nine skills each fire on their own trigger:

| Skill | Fires when |
| --- | --- |
| `openrecord-consult` | Before writing or changing code: find what governs it first. |
| `openrecord-ask` | A question about what the records decide, with no code to change: answer it with the records' paths. |
| `openrecord-capture` | Work finished, or someone wants to define something: decide what the store should say, and write it on a person's yes. |
| `openrecord-audit` | A record is suspected stale: check it against the code, claim by claim. |
| `openrecord-reconcile` | A record was just written or edited: check it against the records it could contradict. |
| `openrecord-onboard` | An empty store: fill it by asking the person, never by inferring. |
| `openrecord-mine` | Code but no records: reconstruct candidates, never write. |
| `openrecord-setup-search` | Once per project, before `search` is used. |
| `openrecord-implement` | Asked to implement records or continue a run: drives one run end to end. |

### 8. Guard the project (`protect`)

`protect` installs the Claude Code guard for this project: the agent can no longer write the store
except through the binary, and cannot change code without a run task in progress. What it enforces is
the [guard a session](guard-a-session.md) flow. Exact syntax:
[`protect`](../reference/cli-claude-code.md#protect).

### 9. Fill the store

An empty project starts with the onboarding skill, which asks the person and writes only what they
confirm. A project with existing code starts with the mining skill, which proposes candidate records
for a person to accept. Either way, each record is written through the
[write a record](write-a-record.md) flow. Every record starts with an unknown compliance state, and
that is the normal starting point, not a backlog of failures.

## Related

- Next: [Write a record](write-a-record.md), [Guard a session](guard-a-session.md).
- Why: [A framework that never decides](../rationale/a-framework-that-never-decides.md),
  [Finding and splitting the store](../rationale/finding-and-splitting-the-store.md),
  [Catalogues are data queried by command](../rationale/catalogues-ship-in-the-binary.md),
  [Search needs embeddings and Jev](../rationale/search-needs-embeddings-and-jev.md),
  [The guard blocks agents](../rationale/the-guard-blocks-agents.md).
- Exact data: [Store commands](../reference/cli-store.md),
  [Search commands](../reference/cli-find.md), [Claude Code commands](../reference/cli-claude-code.md),
  [Store layout](../reference/store-layout.md).
