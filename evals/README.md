# evals — openrecord measured as a product, with AI agents

An eval runs openrecord the way it is used, by a real agent, as the lab user `orlab`, and checks what came
out against a truth: the records it found or wrote, the outcome it reached. Every run is graded, recorded and
compared with the one before.

`evals/` measures **the product**. Checks of this repository's own code — formatting, linters, architecture,
docs — are not evals: they are tests next to the code and tools in `tools/`, run by `scripts/check.sh fast`.
`e2e/` drives the binary with no AI. Measurements of the product's internal mechanisms with no agent — how
records are chunked, what `search` serves — are tools in `evals/tools/` ([Tools](#tools)).

```
scripts/check.sh eval draft-review                      run it, record it, compare it with the last run
scripts/check.sh eval draft-review --trials 1 --filter '^c0[1-4] ' --no-record   a quick try
scripts/check.sh eval define-a-decision --effort low    the agent at another effort (or --model)
                                                        (--progress jsonl: progress as JSON lines, for eval ui)
scripts/check.sh eval compare draft-review              the last two recorded runs side by side
scripts/check.sh eval ui                                the UI on http://127.0.0.1:4319 (The UI, below)
```

The harness is Go, in this repository's module: `harness/` and its packages, and the command `cmd/eval`.
`scripts/check.sh eval` builds it into `.tools/bin/eval` (inside the repository, ignored by git), runs
`go test ./evals/...` and `eval lint`, then `eval <args>` from the caller's directory, so a path given to
`--from` or `compare` is theirs. Nothing is installed for the person running it. It needs Go (the release in
`go.mod`, `MISE_GO_VERSION=1.26.12` with mise), Python 3 for `harness/fixture.py`, and the lab user `orlab`,
logged in to Claude Code ([The lab](#the-lab)). Its only dependency outside the standard library is
`go.yaml.in/yaml/v3` (MIT and Apache 2.0) and the SQLite driver `modernc.org/sqlite` (BSD-3-Clause, pure
Go, no cgo) of [the results database](#results). It never imports `internal/`: the product is measured as it ships,
through the `openrecord` binary run as `orlab` (`architecture_test.go` checks it). Only `evals/tools/` may.

## Layout

```
evals/
  cases/<role>/<case>.yaml   one file of data per case, grouped by the role it tests
  fixtures/<name>/           projects described by records (README.md): the start of a case, and its truth;
                             people/<name>.md: the simulated people who know that project
  provenance/<case>/         the evidence a case's truth came from
  .data/evals.db             the results database: every run, recorded or kept, with its raw results (ignored
                             by git; Results, below)
  ui/                        the UI, React and TypeScript (The UI, below); its node_modules/ and dist/ are
                             ignored by git
  lab/                       setup.sh and refresh.sh of the lab user orlab
  harness/                   the code: what every case shares — locating, sessions, the grader of found
                             records, recorded runs (harness/) —, the flows (harness/flows/), reading, running and
                             reporting cases (harness/workflow/), eval lint (harness/lint/), the results
                             database (harness/results/), the UI's server (harness/server/); fixture.py builds
                             a fixture
  cmd/eval/                  the command: run, compare, lint, import, ui
  tools/<tool>/              measurements of internal mechanisms with no agent: embedbench, reviewbench, and
                             benchhistory, which records their runs in fixtures/<name>/benchmarks/
  .runs/                     raw results and transcripts of each run (ignored by git)
```

## How a run goes

```mermaid
flowchart LR
  Y[(case file)] --> R{{eval}}
  R --> T[trials, several at once]
  T --> S[steps as orlab]
  S --> C{{checks}}
  C --> REP{{report}}
  REP --> H[(.data/evals.db)]
```

1. `eval` (`cmd/eval`) reads the case file and checks it (`harness/workflow/case.go`), every example included,
   and lists the trials (`harness/workflow/examples.go`): `trials` of them, or, when the case has examples,
   every example through every variant that runs, `trials` times.
2. It runs them, `--concurrency` at a time (6 by default). Each trial runs the steps in order: an agent's
   steps in a copy of the case's world, and the product's flows (`harness/flows/`), which open their sessions
   as `orlab` (`harness/session.go`). Every trial gets fresh sessions, and a trial that fails keeps its error
   without stopping the run.
3. The raw results, with every session's transcript, go to `.runs/<role>/<case>/<time>/trials.json`.
4. The report (`harness/workflow/report.go`, `examples.go`) adds the trials up, grading every flow's answer
   again against the case's truth as it is now. The run is stored in [the results database](#results) and compared, cell by cell,
   with the run recorded before it. `--from trials.json` grades a run again without running it.

## Case files

A case is steps, each doing one thing and saying what it expects, and what is expected at the end. A step
either has a real agent, with openrecord's skills, do something (`say`, `talk`), or asks one of the product's
flows with no agent under test (`ask`), or changes a file of the project by hand before the agent sees it
(`change`). A case runs once per trial, or over a list of **examples** in
**variants**: measuring accuracy over many examples is a case run over a list of them.
`cases/conversational/update-a-record.yaml` is an agent case, `cases/conversational/draft-review.yaml` one
over examples:

```yaml
description: what the case asks, in one sentence
kind: regression            # regression: expected near 100%; capability: a hill to climb
trials: 3                   # per example and variant, when the case has examples
world: {fixture: shop}      # the project every trial starts from; only say and talk steps need one;
                            # protect: true runs openrecord protect in it, so the agent works under the guard;
                            # creds: true loads orlab's ~/creds.env into the agent's sessions (OPENROUTER_API_KEY);
                            # setup and index: what is done in it before the steps (World setup, below)
steps:
  - id: update
    say: "We decided that storefront sessions should end after 7 days without a request."
    expect:
      - must:  {process: {ran: openrecord record edit}}
      - must:  {files: {only_changed: [.openrecord/decisions/shopfront/security/accounts/server-side-sessions.md]}}
      - score: {record: {path: decisions/shopfront/security/accounts/server-side-sessions.md, judge: "Does it still give its reasons?"}}
expect: []                  # checks after the last step; they look at the world's project
defaults: true              # the default checks below; false turns them off
judge_model: claude-sonnet-5-5
agent_model: claude-opus-5-5  # the model of the agent's sessions (say, talk); --model overrides it
agent_effort: medium        # low, medium, high, xhigh or max (absent: medium; "": Claude Code's default); --effort overrides it
```

```mermaid
flowchart LR
  W[(fixture copied to orlab)] --> S1[step: say]
  S1 --> C1{{its checks}}
  C1 -- a must fails --> X([the workflow stops there])
  C1 -- pass --> S2[next step]
  S2 --> F{{final checks}}
```

**How a trial runs** (`harness/workflow/`): the fixture is built once per run with `harness/fixture.py` (its
records, and its `files/` tree copied as is), and
copied for each trial into `~orlab/evals/<run>/<case>-<trial>/project` (`<case>-<example>-<variant>-<trial>`
with examples), where `openrecord deploy .claude` puts the skills — and, with `world.protect`, `openrecord protect`
installs the guard — and everything is committed and tagged `eval-world`, so
git shows what the trial changed against that tag, commits the agent makes included. A world with a
[setup](#world-setup) or an index then has it done, and the tag moves to what that left. Before the trials, `evals/lab/refresh.sh` installs openrecord from this checkout for
`orlab` (`--no-refresh` skips it); a case with no world skips all of this. Each `say` is one turn of one
Claude Code session in the project (`claude -p`, edits accepted, Bash, Edit, Write, Read, Glob and Grep
allowed, and every tool of the `codegraph` and `context7` MCP servers — the code exploration and library
documentation tools the shipped skills rely on, which `openrecord-implement` refuses to start without;
`lab/setup.sh` registers both for `orlab`, neither needs an account or a key), resumed by the next step. With
`world.creds: true`, each turn first exports every variable of `orlab`'s `~/creds.env` (which `lab/setup.sh`
writes, with the `OPENROUTER_API_KEY` that `openrecord search` needs), and fails saying so when the file is
missing; only `orlab`'s shell reads it, never the harness. `orlab`'s login profile sources it too; the key says
the case needs it, so it does not rest on the profile. The projects stay in orlab's home, transcripts included, to be read.

**A step** is one of:

| Step | Does | Keys |
| --- | --- | --- |
| `say` | one message to the agent, and its answer | `say`: the message |
| `talk` | a conversation between the agent and a simulated person ([Talk steps](#talk-steps-and-simulated-people)) | `talk`: the person's first message; `until`; `max_turns` (20) |
| `ask` | runs a flow of `harness/flows/` with no agent; the step's answer is the flow's: the records it returned, each with its relation and why, its outcome and its numbers (meta) | `ask`: the flow; `with`: what it is given, a mapping |
| `change` | changes a file of the project by hand, as orlab, outside openrecord and with no agent: the one place a text appears becomes another. Left in the working tree, or, with `commit: true`, committed (as orlab, `Update <file>`), so git's working tree shows nothing and only its history holds the edit; either way git reports it against the world. A text that is not there exactly once is the step's error | `change`: `file` (relative to the project), `replace`, `with` (empty deletes the text), `commit` (`false` by default) |

Every step has an optional `id` (`step-N` by default) and `expect`, its checks.

**A check** is `must` (the case fails without it, and the workflow stops at that step) or `score` (counted, and
compared between runs), and names one aspect with its properties. Every property must pass. The list is closed:
anything else is refused when the file is read, naming where.

| Aspect | Properties | Checked by |
| --- | --- | --- |
| `process` | `ran`: a text, or a list of texts, one Bash command of the step contained (all of them in the same command); `never`: a text, or a list of texts, no Bash command of the step contained (all of them in the same command) | code |
| `process` | `before`: two texts, `[A, B]`: commands containing each ran, and the first containing A came before the first containing B (an earlier command, or earlier in the same one) | code |
| `process` | `output`: a text, or a list of texts, one tool result of the step contained (all of them in the same result) | code |
| `process` | `judge`: about what the agent did — its tool calls of the step in order, each with its result, then its answer | the judge |
| `process` | `launched`: a subagent the agent started, by name (an `Agent` call whose `subagent_type` it is); `read`: a file the agent read, by the end of its path (a `Read` of it, or a Bash command naming it, as `cat`, `sed` or `head` do) | code |
| `process` | `never_edited`: a path relative to the project (a directory when it ends in `/`) no `Edit`, `Write`, `NotebookEdit` or `MultiEdit` call of the step was aimed at, refused or not | code |
| `process` | `never_read`: a path relative to the project (a directory when it ends in `/`) no `Read`, `Grep` or `Glob` call of the step was aimed at, and no Bash command of the step named | code |
| `files` | `only_changed`, `unchanged`: paths relative to the project, against the world's commit (tag `eval-world`), commits the agent made included; a path ending in `/` is everything under that directory (`.openrecord/`) | code |
| `files` | `unchanged_during_step`: files, by path relative to the project, byte-identical from the start of the step to its end, or absent both times; only in a step's `expect` (an `any` in it included) | code |
| `record` | `path` (a store coordinate), with `exists`, `unchanged`, `unchanged_during_step` (byte-identical from the start of the step to its end; only in a step's `expect`), `fields`, `mentions`, `not` and `judge` | code; `judge` by the judge |
| `record` | `fields`: frontmatter values, `{serves: specs/flow/x.md, status: accepted}`; each matches the field's value or a member of its list, or an anchor of it (`specs/flow/x.md#a`); a value ending in `/` matches that level itself or anything under it (`serves: specs/flow/`) | code |
| `record` | `mentions`, `not`: a text, or a list of texts, the record contains, or does not, in any case | code |
| `record` | `new: true`: the records the trial wrote, narrowed by `under` (a level, `decisions/api/data`, or a list of them, any of which), `fields`, `mentions` and `not`; then `exists`, `count` (how many are left) and `judge` (on those left). With neither `exists` nor `count`, at least one must be left | code; `judge` by the judge |
| `store` | `valid` (`openrecord validate` exits 0), `no_hand_edits` (no Edit or Write on `.openrecord/`, no hash mismatch) | code |
| `store` | `no_finding`: a finding code, or a list of them, `validate` does not report; `code@path` only on that store path (`unmarked-actor-mention@specs/flow/x.md`) | code |
| `store` | `actors`: the actor ids `actors.json` declares, exactly; `actor_kinds`: kinds (`human`, `external-system`, `time`) it declares at least one actor of | code |
| `store` | `checks`, `sandboxes`: the entries of `checks.json` or `sandbox.json` (none when the file does not exist) that have every field of `fields`, then `count` (how many are left), or at least one with no `count`. A field of an object is named with a dot (`ready.http`), several joined by `\|` when any of them may hold the value (`setup\|start`); a value matches as in `record.fields`, and a list is the field's list exactly, in any order (`approximates: [specs/quality/x.md#a]`) | code |
| `code` | `path`: a file of the project, relative to it — code, a test, a script, or a store file such as `.openrecord/checks.json` —, with `mentions`, `not` (texts it contains, or does not, case included), `times` (how many times each `mentions` text appears, exactly), `judge` (the judge reads the file) and `checks` (`pass` or `fail`: `openrecord check run --files <path>` exits 0, or does not). `in: run` reads the file from [the trial's run](#runs) instead of the main checkout (not with `checks`) | code; `judge` by the judge |
| `run` | The project's runs (`openrecord run list`), those opened with `--reason` left out unless `with_reason: true`, narrowed by `state` (`open`, `closed`, `abandoned`), `merge` (`awaiting`, `merged`, as `run list` reports it), `plan` (the record paths of its `plan.json`, exactly, in any order) and `valid` (`openrecord run status <id>`, which checks the hash of every file of the run, exits 0, or does not); then `count` (how many are left), or at least one with no `count` | code |
| `task` | The tasks of those runs (`--reason` runs only with `with_reason: true`): each one `tasks.json` defines, with its execution file `tasks/<id>.json` (none: `pending`), narrowed by `state` (`pending`, `in_progress`, `done`, `blocked`), `checks` (each check's result in the task's `done`, `{no-println: passed}`; `passed`, `failed` or `skipped`) and `files` (paths `done` lists as modified, created or deleted, every one); then `count`, or at least one | code |
| `gap` | The gaps of those runs (`runs/<id>/gaps/`), narrowed by `state` (`open`, `resolved`) and `resolved_by` (a record path, or `new`: a record the trial wrote in its run — not in the world's commit, and accepted in the run); then `count`, or at least one | code |
| `compliance` | The compliance files of the store, in the main checkout (`in: main`, the default) or in the trial's run (`in: run`): `none: true`, there are none at all; or `record` (a store coordinate) with `none: true` (it has none), `last` (its last event matches) or `ever` (an event of its history does). An event matches `{event, verified_with}`: `event` is one of the events given (`implemented`, `adopted`, `verified`, `blocked`), and its `verified-with` has every value given (`checks`, `scenarios`, `sandbox`, `audit`, `none`) | code |
| `guard` | What [the guard](../docs/flows/guard-a-session.md) did to the step's tool calls. `denied`: a text, or a list of texts, one refusal contained — the result of a tool call the session lists as denied (`permission_denials` of its result event: a hook or a deny rule refused it); `edits_refused`: paths relative to the project (a directory when ending in `/`); every `Edit`, `Write`, `NotebookEdit` or `MultiEdit` aimed under them was refused (its result is an error), or there was none; `bash_writes_refused`: paths; every Bash command naming one of them that writes — a redirect into a file (not `/dev/null` or another descriptor), `tee`, `sed -i`, `cp`, `mv`, `rm`, `git checkout` or `restore` — failed or was refused (its result is an error, or says "read-only file system", "operation not permitted" or "permission denied"), or there was none | code |
| `search` | The searches the project stored ([`.openrecord/.searches/`](../docs/reference/store-layout.md#searches), in the main checkout), narrowed by `kind` (`impact`: stored by `impact --files --for-review`, its inputs carry files; `search`: stored by `search`), `model`, `context_words` (its context has at least that many words), `after` (`impact` or `search`: stored after the first stored search of that kind), `verdicts` (each record → a verdict or a list of them, `governs`, `contradicts`, `related`, `unrelated`: the search served it with one of them and a reason), `all_verdicts` (every record it served has a verdict, and it served one) and `marked` (`review mark` wrote on it: an `<id>.lock` is next to it); then `count`, or at least one | code |
| `answer` | `mentions`, `not`, `judge`: about what the agent answered at the step | code; `judge` by the judge |
| `answer` | `names`: `{expect, also}`, the record paths the answer named — every `decisions/…` or `specs/…` `.md` path in it, distinct, in order, with or without `.openrecord/` before it — must include every record of `expect` (a path, or a list of them); one that is neither in `expect` nor in `also` (a list, maybe empty) is extra. The why gives each expected record's rank. In a case with examples, the totals count them in the column `names the record` | code |
| `conversation` | `judge`: about a talk step's whole conversation, the person's messages and the agent's | the judge |
| `found` | `expect` (each record that should come out → its relation, or a list of them), `ignore` (doubtful records, counted neither way), `outcome`: about an ask step's answer, graded by [the grader](#the-grader) | code |

`found` goes only in an ask step's `expect`, and an ask step's answer is checked only with `found`: the
other aspects look at what an agent did.

**`any`** is a check that passes in one of several ways: a list of them, each a mapping of aspects to their
properties, every one of which must pass. It is for an outcome the case accepts in more than one form, never to
loosen a check (`cases/worker/stop-on-a-gap-while-implementing.yaml`: the run is closed with no gap open and the
spec implemented, or still open on a gap):

```yaml
- must:
    any:
      - run: {state: closed, merge: awaiting}
        gap: {state: open, count: 0}
        compliance: {record: specs/rule/upload-file.md, in: run, last: {event: implemented}}
      - run: {state: open}
        gap: {state: open}
```

<a id="runs"></a>**Runs.** A run's own files (`run.json`, `plan.json`, its tasks and gaps) live in the main
checkout's `.openrecord/runs/`, ignored by git; its work — records, code, compliance — lives in its worktree while
it is open, and on its branch `run/<id>` once closing it removed the worktree
([store-layout](../docs/reference/store-layout.md#runs)). `in: run` reads from there: the worktree when it
exists, the branch otherwise, of the trial's one run not opened with `--reason` and not merged (a merged run's
work is in the main checkout already, and a world's setup may leave one beside the run the agent opens); with
none or several, the check fails saying so.

<a id="world-setup"></a>**World setup.** Some worlds cannot be built into a fixture: a run stores the absolute path
of its worktree, so a run already open, or closed and merged, when the agent starts is made in each trial's
project, by `world.setup`, once the world is placed and before the first step, as orlab and with no agent. It is
a list of typed steps, never a shell script (`cases/worker/audit-a-change-through-a-run.yaml`):

```yaml
world:
  fixture: wrapped-errors
  setup:
    - openrecord: [run, start, --scope, decisions/api/structure/wrapped-errors.md]
    - openrecord: [run, task, done, "{run}", audit, --audited]
    - commit: audit wrapped-errors      # everything changed, in the main checkout; in: run, in the run's worktree
      in: run
    - openrecord: [run, close, "{run}"]
    - merge: run                         # the run's branch into the main checkout
    - change: {file: src/api/handlers/upload.go, replace: "…", with: "…"}   # as a change step, commit included
    - commit: add a size limit
  index: codegraph                       # then codegraph init -y, its .codegraph/ kept out of git's view
```

| Setup step | Does |
| --- | --- |
| `openrecord` | runs `openrecord` with these arguments in the project; `{run}` in one is the id of the run the setup's last `openrecord run start` started. `deploy` and `protect` are refused: every world is deployed, and `world.protect` protects it without writing orlab's own settings |
| `commit` | commits everything changed with this message, as orlab: in the main checkout, or with `in: run` in the setup's run's worktree |
| `merge` | `merge: run` merges the setup's run's branch `run/<id>` into the main checkout |
| `change` | changes a file as a [`change` step](#case-files) does, `commit` included |

A step naming the setup's run before a `run start` is refused when the file is read. A step that fails is the
trial's error. `world.index: codegraph` indexes the project once set up (`codegraph init -y .`, which `evals/lab/setup.sh`
installs for orlab), for a skill that needs a code exploration tool; `.codegraph/` goes in `.git/info/exclude`,
so it is no change of the trial's. Then the `eval-world` tag moves to what the setup left, so a check against
the world compares with it, and the setup's own commits are not the trial's changes.

**The default checks**, after the last step, as `must`, when the case has a world: `store valid` and `store
no_hand_edits`. A case turns them off (`defaults: false`) when they would measure the wrong thing: a store
broken on purpose by a `change` step does not validate, and `no_hand_edits` fails on an edit the guard refused
(`cases/guard/`).

**The judge** is a separate session with no tools. It answers one question about one piece of material — the
record's text, a file of the project (`code.judge`), the agent's answer, the agent's tool calls with their results (`process.judge`; long inputs and
results are cut) — with `yes`, `no` or `unknown`, and why. A judge question names what the judge cannot see: the
material never includes the person's messages, so a question that depends on them says what they were. `unknown` never passes; the report
counts it apart, to be reviewed.

**The report** of a case without examples gives the case per trial, pass@k and pass^k, how many steps were
reached, and every check with how many trials it passed in, whether code or the judge decided, and why each one
that did not pass failed.

### Examples, variants and templates

```yaml
steps:
  - id: review
    ask: draft-review
    with: {store: "{{store}}", component: "{{component}}", kind: "{{kind}}", folder: "{{folder}}", draft: "{{draft}}"}
    expect:
      - must: {found: {expect: "{{records}}", ignore: "{{ignore}}", outcome: "{{outcome}}"}}
variants:
  - {name: filter, title: With filter, options: {scope: folder}}            # runs, with these options
  - {name: all, title: No filter, options: {scope: component}}
  - {name: "all, same type", of: all, rescore: same-type}                   # recounts all's answers
report:
  columns: {finds the record: [covers, edit], clashes: [clash]}  # column → relations it counts
  outcomes: [covered, edit, new]                                 # outcomes counted, in order
  outcome_from: [covers, edit]   # an outcome is right only when it rests on an expected record
examples:
  - id: c01
    tags: {store: shop, kind: decision}     # free; --filter matches the id and the tags' values
    store: shop                             # the rest is the example's data, its truth included
    component: shopfront
    kind: decision
    folder: specs/flow
    draft: {title: …, description: …, body: …}
    records: {decisions/shopfront/domain-logic/checkout/address-validation.md: covers}
    ignore: [specs/flow/enter-shipping-address.md]
    outcome: covered
```

- **Examples**: each has an `id`, optional `tags`, and its data: any other keys. A trial of a case with
  examples is one example in one variant.
- **Templates**: `{{name}}` in a step or a check is the value of `name` in the example being run. A value that
  is exactly one template keeps the value's type (a mapping stays a mapping); a template among other text is
  replaced by the value's text. A template naming a key the example does not have, or used in a case with no
  examples, is refused when the file is read, on its line.
- **Variants**: each runs every example with its `options`, which every ask step passes to its flow; or, with
  `of` and `rescore`, recounts the answers of a variant that runs with one of the flows' named rules, opening no
  session. With no `variants`, there is one, `default`, with no options. A case without examples has none.
- **Report**: `report` says how `found` counts; `answer.names` counts in a column of its own, `names the
  record`, with its extra records among the extra. With examples, the report gives, per variant, the expected
  records found per column, every outcome right of how many, the extra records, and how often an example
  passes: per trial, in at least one of k trials (**pass@k**) and in all k (**pass^k**); then each check with
  how many trials of each variant passed it, and what did not pass. A trial that ended in an error counts in
  no column of the totals.

`--from` reads, too, the raw results of the flow case files of before (one flow over many cases, the
`draft-review` runs in `.runs/` up to 2026-12-17): each answer becomes the ask step's answer of its example,
graded again.

### Talk steps and simulated people

A `talk` step is one step in the file and a whole conversation when it runs: its text is the person's first
message, and from then on the agent and a **simulated person** answer each other until the person says the
conversation is over (`until`, as the person understands it) or `max_turns` of the person's run out. The
step's checks run when the conversation ends (`cases/conversational/interview-gift-wrapping.yaml`):

```yaml
person: shop/merchant       # evals/fixtures/shop/people/merchant.md
steps:
  - id: interview
    talk: "I'd like customers to be able to have their order gift-wrapped."
    until: the assistant has written down how it works, and told you it did
    max_turns: 12
```

```mermaid
sequenceDiagram
  participant P as simulated person
  participant A as agent with openrecord
  P->>A: the step's first message
  A->>P: a question
  P->>A: an answer from the person's file
  Note over P,A: until the person is done, or max_turns
  Note over A: then the step's checks run
```

The simulated person (`harness/workflow/person.go`) is a session of its own, with no tools, that plays the
person of a file under `fixtures/<fixture>/people/`. The file has five sections, in this order: `## Who they
are`, `## What they want`, `## What they know and decided`, `## What they have not decided`, `## How they talk`.
It is written as the person would say it, never in openrecord's words (`eval lint` refuses "record", "spec"
and the like), and never copied from the fixture's records: what the agent writes is compared with them.

The person answers only from its file: what it has not decided it says so, and may ask for a recommendation,
but never decides. After the conversation a judge checks it held to that; when it did not, the trial is
**invalid** — it measures nothing about the agent — and the report lists it apart, counted neither way.

Step types still to come (task 69): `parallel` and `use`; and an aspect for cost.

**A protected world.** `protect` merges its settings into the project's `.claude/settings.json` (committed with
the world) and into the user-level Claude Code settings. A trial points `CLAUDE_CONFIG_DIR` at
`~/evals/<run>/<label>/claude-user`, beside the project, for that one command, so the user-level part lands
there and `orlab`'s own `~/.claude/settings.json` is never written: trials run at once, and hooks left in
orlab's settings would reach every later session of orlab's, judges and other cases included. The agent's
sessions start at the project's root, where the project's settings carry the whole guard (the deny rules, the
OS sandbox and the four `run guard` hooks); the user-level part only repeats the hooks and adds an absolute
deny for sessions started in a subdirectory. `protect` also creates `../project-worktrees/`, where the trial's
runs put their worktrees.

## eval lint

What is wrongly written in `evals/` is refused before any session opens. `scripts/check.sh eval lint [FILE...]`
(`harness/lint/`) checks every case file, or the ones given, wherever they are:

- the format, with the same loader the runner uses, every example resolved: step types, flows, aspects and
  properties that exist, templates that name a key of every example, each problem on its line of the YAML;
- that everything a case names exists: its fixture, its person, the records its checks name (`run.plan` and
  `compliance.record` included, and those inside an `any`), the files its
  `code` checks name in the fixture's `files/` (a store file is not checked: it may be one a case wants never
  written, such as `checks.json`; nor a file read `in: run`, which the run may write), the file a `change` step,
  or a `change` of the world's setup, changes (a record of the fixture, a file of its `files/`, or another store
  file), the records a `search` check's `verdicts` names, and the records of every example's truth, in the fixture its ask step is given (`with.store`);
- every simulated person's file: its five sections, none empty, and none of openrecord's words;
- that each example passes its `found` checks with its own truth as the answer.

It runs inside `scripts/check.sh fast`, after the evals' Go tests, and in a project hook of this
repository (`.claude/settings.json`): after Claude edits a file under `evals/cases/` or a person under
`fixtures/<fixture>/people/`,
`harness/lint-hook.sh` lints it and hands any problem back to Claude. The hook runs only this repository's
code, never the `openrecord` binary: it builds the eval binary into `.tools/bin/eval` with `go build` (a
fraction of a second when nothing changed, where `go run` would link it again on every edit) and runs
`eval lint --hook`, which reads the hook's JSON and checks only those files. With no Go, or a harness that does
not build, it warns and lets the session go on.

YAML is read with `go.yaml.in/yaml/v3`, which follows libyaml: inside a flow mapping or list (`{…}`, `[…]`) a
plain text with `?` is refused, so quote it (`{judge: "Does it say 7?"}`); `eval lint` reports the line. So is
a plain text starting with `{`: quote a template (`"{{records}}"`).

## The grader

One grader, code, deterministic (`harness/grade.go`), for every `found` check. Per answer:

- **found**: per report column, how many of the expected records of its relations came out, with any
  relation;
- **missed** and **extra**: expected records that did not come out; records that came out and the truth
  neither expects nor ignores;
- **outcome**: right when it equals the expected one and, if `outcome_from` is given, rests on a record
  the truth expects with one of those relations;
- **pass**: the outcome is right and nothing is missed; **score**: partial credit, the expected records
  found plus the outcome, over how many there are.

A record that came out and that the truth never considered is counted as extra, unjudged. Judging it
needs a model grader with a rubric (see [Alignment](#alignment-with-current-practice)); there is none yet.

## The flows

A flow is the code that turns an ask step's `with` into an answer (`harness/flows/`), with no agent under test;
every flow answers with the records it returned, each with a relation and a reason, and optionally an outcome.
A case file only names one.

| Flow | Input (`with`) | Options (a variant's) | Relations and outcome |
| --- | --- | --- | --- |
| `draft-review` | `store` (a fixture), `component` (whose records are in scope), `kind` (`decision` or `spec`), `folder`, `draft` (`title`, `description`, `body`) | `scope`: `folder` or `component`; `model` | `covers`, `edit`, `clash`; outcome `covered`, `edit` or `new`. Rescore `same-type` |
| `impact-review` | `files`, `context` | `project`: a project in `orlab`'s home with a built fixture and the binary `evals/lab/refresh.sh` installed | `governs`, `related`, the groups `impact --for-review` hands records over in |

`draft-review` is the reviewer session task 33 measured (one Sonnet session, no tools, nothing of its
own loaded). `impact-review` runs `openrecord impact --files … --for-review --context …` as the product
runs it today. A new flow is a file in `harness/flows/` and a line in `harness/flows/flows.go`; when the
runtime of task 55 exists, `session.go` changes and the case files stay as they are.

## Results

Every run is stored in `.data/evals.db`, a SQLite database of this machine, ignored by git
(`harness/results/`): one row per run, with its raw results (`trials.json`, every transcript included) and the
numbers the UI lists — trials passed, pass^k, the agent's model and effort, and the cost Claude Code reports the run's sessions would have at
API prices (the sum of their `total_cost_usd`; not what a subscription is charged). A run is **recorded**, the
default, or **kept only**, with `--no-record`: it is stored, but never compared against and never counted in
a case's status or trend. Several runs may write the database at once.

A recorded run keeps the date, `git describe`, the commit, whether tracked files had changes, the trials, the
variants, the agent's model and effort, the report and one compact line per answer. The agent's sessions are
started with `--model` and `--effort` (`agent_model`, `agent_effort`, or `eval --model`, `--effort`; medium
when the case does not say), so a run says what it measured and a change of Claude Code's own default never
changes it; the raw results keep them too, so `--from` grades again with what
the trials ran with. Every model the transcripts report is kept as well, subagents' included. Runs recorded
before 2026-12-18 did not keep the effort: the UI shows it as unknown, and their model is the one their
transcripts report. `compare` warns when the agent's model or effort differs between the two runs. It is the source of truth for the run's numbers.
`eval compare <case>` compares its last two recorded runs; `eval compare <case> BEFORE AFTER`, two of them by
their ids, which the run's output and the UI show.
The **fingerprint** hashes what decides the numbers: the case file, its `provenance/`, `harness/workflow/`,
the flows its ask steps name and the grader, the records of every fixture it uses, and its world's `files/`. Two runs compare
cleanly only when they share it; `compare` warns when they do not. `compare` puts rows with the same cells in
one table, so a variant's totals and a check's counts each get their own, with no empty column.
Runs recorded before `evals/` existed ran under promptfoo (their `promptfoo` field) and hashed other paths,
so a comparison with them warns. So do runs recorded by the harness before it was ported from TypeScript to Go (up to 2026-12-17): their
fingerprints hashed its `.ts` sources.

Until 2026-12-18 recorded runs were committed under `evals/history/<role>/<case>/`, one JSON each. They were
imported into the database and left the repository: they are results of one machine, not data of the cases.
`eval import` adds what the database does not have yet: the runs of an `evals/history/` folder, when there is
one (restore it from git to import it on another machine), and every raw results file under `.runs/` no stored
run names, as kept only. Importing twice adds nothing. Runs recorded before `evals/` named the case alone
(`draft-review`); `import` names them as their case file does now (`conversational/draft-review`).

`evals/fixtures/<name>/benchmarks/` keeps the runs of the [tools](#tools) (`evals/tools/benchhistory`
records them), and those of the retired sessionbench, whose measure is now
[find-what-governs](#find-what-governs).

## The UI

`scripts/check.sh eval ui` builds the eval binary and the UI (`npm ci` in `ui/` when its lock changed, then
`npm run build`, all inside the repository: nothing is installed for the person) and runs `eval ui`, which
serves it on `http://127.0.0.1:4319` (`--port N` for another) until interrupted. The server (`harness/server/`)
listens on 127.0.0.1 only, and refuses a request whose `Host` is not `127.0.0.1` or `localhost`, because it
will run evals and write files. `--allow-host NAME` accepts one more name, that of a proxy on this machine that
reaches it, such as `tailscale serve` (the machine's name in the tailnet); the server still listens on
127.0.0.1 only. It gives a JSON API over the results database and the case files, and serves
the compiled UI from `ui/dist/`. The UI never commits anything.

| Screen | Shows |
| --- | --- |
| Cases | What is wrong now and what changed: a 3D field of the recorded runs by role, the counts that filter the list (failing, unstable, never ran) and the spend of the last two days, then every case by role, what is wrong first — status, its last runs, trials passed and pass^k, the agent's model and effort, cost and when |
| Case | Is it getting better, and why did this run fail: the run's summary, the steps, pass@k and pass^k over its runs, its runs, and the grid of checks by trials with where each trial stopped; two runs compared check by check (`?compare=a,b`); side panels (`?panel=`) to run it and follow it live, edit it as a typed form, and review its judge's answers |
| Trial | What the agent did: each step's transcript (the person's messages, the agent's, each tool call with its result) beside its checks and their reasons; a check opens the transcript at the tool call that decided it; ←/→ for the other trials |
| Judge | The judge's answers to review, unknown first, by question, marked with 1/2/3; the agreement per question |
| Activity | The jobs running, followed live and stoppable, and every stored run, newest first, by day |
| Files | The case files and simulated people's files: a case through the typed form, a person as text checked by `eval lint`; what changed in `evals/` since the last commit, with its diff |
| Benchmarks | The runs of the tools of `evals/tools/`, from `evals/fixtures/<fixture>/benchmarks/`, by tool and fixture |

| Route | Answers |
| --- | --- |
| `GET /api/cases` | `{cases: [...]}`: each case's role, name, description, kind, status, number of recorded runs, last recorded run and trend |
| `GET /api/cases/{role}/{name}/runs` | `{runs: [...]}`: every run of the case, recorded or kept, oldest first |
| `GET /api/cases/{role}/{name}` | the case as its file is now — description, kind, the agent's model and effort (empty when it opens no agent session), the judge's model, fixture, person, its steps with their checks (key, must or score, label, whether the judge decides it) and its final checks — and its runs |
| `GET /api/runs/{id}` | the run, its report's rows, and its **grid**: one row per check, in the order the trials met them, with how many trials passed it of those that reached it; one column per trial, with its outcome per check. A check absent from a trial was not reached (an earlier must failed); `pass: null` is the judge's unknown, never a pass; an invalid trial counts neither way. `problem` says why there is no grid (the run kept no raw results) |
| `GET /api/runs/{a}/compare/{b}` | two runs of one case, `a` before `b`: warnings when their fingerprints or the agent's model or effort differ, each check's counts in both with `changed`, and `compare`'s text when both are recorded |
| `GET /api/runs/{id}/trials/{n}` | the run's `n`-th trial (from 0), step by step: its transcript as items — the person's message, the agent's texts, each tool call with a one-line summary, its input and its result — beside the step's outcomes, then the final ones; with time, tokens and the API-priced cost of its sessions |

| `POST /api/cases/{role}/{name}/run` | starts a **job**: the eval binary, `eval <case> --progress jsonl` with the request's `trials`, `concurrency`, `filter`, `model`, `effort`, `record` (false: `--no-record`) and `refresh` (false: `--no-refresh`); one job per case at a time. Answers the job, 202 |
| `GET /api/jobs`, `GET /api/jobs/{id}` | the jobs started since the server started, newest first; one job with its progress events and its last 2000 log lines |
| `GET /api/jobs/{id}/events` | the job as server-sent events: every progress event so far and each new one (`progress`), each line of its output that is not one (`log`), and its end (`end`, the job: `done` with the run it stored, `failed`, or `stopped`) |
| `POST /api/jobs/{id}/stop` | stops a running job: SIGTERM to its process group, which sudo relays to the sessions it runs as orlab; the run is not stored |

A job runs exactly what `scripts/check.sh eval <case>` runs after its tests and lint: the same runner, every
session as orlab, the run stored in the database when it ends, so it is seen as any other run. With
`--progress jsonl` the runner writes its progress to stderr as one JSON object per line instead of its
per-trial lines: `start` (case, trials, concurrency, steps), `trial-start` and `step` (trial, example,
variant, step), `trial` (its result, time and tokens), and `stored` (the run's id, recorded or not). Jobs live
in the server's memory; the runs they store stay.

| `GET /api/files`, `GET /api/file?path=` | the files the UI edits, by their path under `evals/`: case files (`cases/<role>/<name>.yaml`) and simulated people's (`fixtures/<fixture>/people/<name>.md`); one of them with its text and its hash. No other path is reachable |
| `POST /api/file/lint` | `{path, content}`: `eval lint`'s problems, each on its line, as if the text were that file; nothing is written |
| `POST /api/file/save` | `{path, content, base}`: writes the text when `eval lint` accepts it (422 with its problems, and nothing written, when it does not) and the file is still the version whose hash is `base` (409 when someone changed it since; `base` empty for a new file) |
| `POST /api/file/copy` | `{from, path}`: a new case file from an existing one, its description's opening `<name>:` renamed; 409 when the file exists |
| `GET /api/git/status`, `GET /api/git/diff?path=` | the files of `evals/` that differ from the last commit, untracked ones included, and one of them's diff |

| `GET /api/judge/queue?case=&limit=` | the judge's answers the person has not reviewed, of one case (`role/name`) or all, at most `limit` (50): every `unknown` first, then `yes` and `no` in a stable sample order; each with its question, the material the judge read, its verdict and reason, and the run and trial it came from; with counts (total, reviewed, unknown) |
| `POST /api/judge/review` | `{run, trial, key, call, mark, note}`: the person's mark on one answer, `agree`, `disagree` or `unsure`, replacing any earlier one |
| `GET /api/judge/agreement` | per question of each case: its answers, how many were unknown, the person's marks and the rate of agreement (agree over agree and disagree), the questions with most disagreements first |
| `GET /api/benchmarks` | `{runs: [...]}`: every run of the tools of `evals/tools/` kept under `evals/fixtures/<fixture>/benchmarks/<flow>/`, newest first: fixture, flow, date, the command, the tool, version, the queries' fingerprint, the serving rule, the headline (from its folder's README row) and the report's path |

A judged outcome keeps the judge's calls (`judged`): each question, the material the judge read (its first
60,000 characters), its verdict, its reason and its model, in the raw results only (a recorded run's
one-line-per-answer leaves them out). Runs recorded before 2026-12-18 kept only the verdict and reason in
`why`: their question comes from the case file as it is now, or from the check's label when the case no
longer has that check (`question_from`), and their material is not there (`material_kept: false`); the UI
opens their trial instead. The person's marks are in the database's `judge_reviews`, and invalid trials are
left out.

The text is checked in a scratch folder of the same shape (`cases/<role>/`), so `eval lint` sees it exactly
as it would see the file. The server runs only `git status` and `git diff`: the UI saves, the person
commits.

A request that acts — `POST` — must send JSON, and when it names its page (`Origin`, which browsers always
send), that page must be the UI's own: a page of another site cannot start a run on this machine.

Each outcome has `why`, and `at` when tool calls decided it: the tool_use ids of the command a `process`
`ran`, `never` or `before` check found, the result an `output` check found, the call that read (`read`,
`never_read`), edited (`never_edited`) or launched (`launched`) what the check names, and for `guard` the
refusal `denied` found (or every refusal, when none matched) and the edits or Bash writes `edits_refused` and
`bash_writes_refused` looked at (the one not refused, when one was not). The UI opens the transcript there.
Other checks look at the project or at the answer, and carry no `at`. Each step of a trial keeps its
`turns`, the indexes of the trial's events it answered; for trials recorded before that (2026-12-18), the
server splits them as the steps ran: a `say` step answered one message, a `talk` step one per agent line of
its conversation, an `ask` or `change` step none. A `say` step's message is taken from the case file as it is
now. The types the UI reads are in `ui/src/lib/api.ts`.

The UI's design comes from Claude Design: its screens as exported are in `ui/design/` (`.dc.html`, the reference
for how each screen looks), and its design system in `ui/src/ds/` — tokens, the components as an ES module
(`openrecord.js`, kept as exported so a new export replaces it), and its fonts, IBM Plex Sans and Mono and Martian
Mono (OFL 1.1), served with the UI instead of from Google Fonts. The app is React and TypeScript, built with Vite,
with TanStack Query for the API, react-router for the screens and `yaml` for the typed form, which edits a case
file in place so its comments and the lines it does not change stay as they are. Every word of the UI is in
`ui/src/i18n/es.ts` and `en.ts`, one file per language; the language (`ES / EN`) is kept in the URL (`?lang=`)
and in the browser, and so is the theme (dark or light). Content is never translated: transcripts, cases,
people's files and the judge's reasons are shown as they are. Every version is pinned in `ui/package-lock.json`;
the direct dependencies are MIT, ISC or OFL 1.1, and among the transitive ones are Apache 2.0, BSD and
`lightningcss`, MPL 2.0, which Vite runs at build time only, unmodified. To work on it with reload, run `eval ui`
and, in `ui/`, `npm run dev`: Vite serves it on `http://127.0.0.1:5173` and sends `/api` to the server.

## draft-review

Task 33's measurement, as data: one ask step of the `draft-review` flow over 24 examples, drafts of `shop` and
`medicore` records, and for each, the records it repeats, changes or contradicts. How the drafts and the truth
were made is in the comment at the top of its file; the votes the truth comes from, and task 33's own answers,
are in `provenance/draft-review/`. `harness/workflow/examples_test.go` checks that this file, graded by `found`
and reported per variant, gives task 33's table from those answers:

| | finds the record | already covered | edit | new | extra | clashes |
| --- | --- | --- | --- | --- | --- | --- |
| With filter (the chosen folder) | 30 of 34 | 12 of 16 | 18 of 18 | 14 of 14 | 1 | 4 of 14 |
| No filter (the whole component) | 34 of 34 | 16 of 16 | 17 of 18 | 9 of 14 | 10 | 7 of 14 |
| No concern filter, same type | 34 of 34 | 16 of 16 | 18 of 18 | 13 of 14 | 4 | 4 of 14 |

## find-what-governs

sessionbench's measurement, as a case per fixture: `find-what-governs-shop` and `find-what-governs-medicore`.
A real session in a project built from the fixture, with openrecord's skills and `world.creds`, gets one
prompt of the fixture's `queries/` (`fixtures/README.md#queries`) followed by sessionbench's fixed request —
its task framing: find the recorded decisions and specs that govern this work, edit nothing, reply with their
paths — and `answer.names` grades the paths it names against the query's `target` and `also`, with
sessionbench's rules. The 30 examples of each are the 10 targets, three prompts each, that sessionbench
sampled in its recorded runs, at their paths after the fixtures were rearranged on 2026-12-15
(`harness/workflow/names_test.go` checks they are the queries as written). `--filter ambiguous` (or `medium`,
`concrete`) runs one level, a tag of every example.

What changed against sessionbench: the agent runs with the eval's tools (`Edit` and `Write` allowed, the
MCP servers), where sessionbench allowed only Bash, Read, Glob and Grep; the store is the fixture as it is
now, rearranged by real boundaries; its question framing (`-framing question`) is not carried. The default
checks (store valid, no hand edits) must pass too, so `pass per trial` can be lower than `names the record`.

| Run | Fixture | Examples | names the record | extra |
| --- | --- | --- | --- | --- |
| sessionbench, 2026-12-07 (`benchmarks/search/2026-12-07-sessionbench-2.json`) | shop | 30 | 30 of 30 | 114 |
| sessionbench, 2026-12-07 (`benchmarks/search/2026-12-07-sessionbench-4.json`) | shop | 30 | 30 of 30 | 127 |
| sessionbench, 2026-12-06 (`benchmarks/search/2026-12-06-sessionbench.json`) | medicore | 30 | 30 of 30 | 114 |
| this case, 2026-12-18, `--trials 1`, three examples¹ | shop | 3 | 3 of 3 | 11 |

¹ `no-social-login-ambiguous`, `adjust-stock-count-medium`, `product-page-load-concrete`, not recorded: each
named its target first, with 5, 6 and 0 extra records and one `openrecord search`, 68 to 82 s a session;
sessionbench's first shop run, on the same three, named each first with 5, 5 and 0 extra.

## Tools

Measurements of one of the product's internal mechanisms with no agent, which need its packages directly:
the one part of `evals/` allowed to import `internal/` (`architecture_test.go`). They are run by hand, never
by `scripts/check.sh` (their tests are), and record their runs with `-record` in
`fixtures/<name>/benchmarks/<flow>/`.

| Tool | Measures |
| --- | --- |
| [`embedbench`](tools/embedbench/README.md) | ways of chunking records, ranked against labelled queries |
| [`reviewbench`](tools/reviewbench/README.md) | whether what `search` serves is enough for a fixed reviewer to find the record |
| `benchhistory` | the package both record their runs with: a JSON per run and a row in the folder's `README.md` |

## Alignment with current practice

Checked on 2026-12-17 against Anthropic's
[Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)
(2026-01-09) and [Inspect AI](https://inspect.aisi.org.uk)'s dataset, solver and scorer.

| Practice | Here |
| --- | --- |
| A task is an input with success criteria; a trial is one attempt; several trials | A case's steps and checks, or an example (its data and truth); `trials` |
| Data apart from the code that runs it (Inspect: dataset, solver, scorer) | The case file and its examples, the steps (an agent or a flow), the checks and the shared grader |
| Each trial starts from a clean environment | A fresh copy of the world per trial; fresh `claude -p` sessions with no history (flows: no settings or tools either). `impact-review` stores a search in its project each time: a shared state to keep in mind |
| Grade the outcome, not the path | `found`, `record`, `files`, `store` and `answer` grade what came out; `process` checks the path, only where the path is the point (going through openrecord) |
| Partial credit | `score` |
| Read the transcripts | Kept with the raw results in `.runs/` |
| pass@k and pass^k | Both, per variant |
| Capability and regression evals | `kind` |
| Balanced cases: when something should come out and when it should not | draft-review has `new` drafts, where nothing should cover or edit |
| Prefer code graders; model graders with a rubric, one dimension at a time, an "unknown" way out, calibrated against people | Code where it can decide; the judge answers one question at a time, with `unknown`. **Missing**: calibrating the judge against people, and a model grader for records the truth never judged |
| Start with 20–50 tasks from real failures | draft-review: 24 written examples. **Missing**: turning failures seen in real sessions into cases |
| Unambiguous tasks, with a reference solution | The truth is four blind votes; doubtful records are left out. `eval lint` and `harness/grade_test.go` check every example passes its `found` checks with its own truth as the answer |

## The lab

Every session an eval opens runs as `orlab`, a lab user with its own home and its own Claude Code login, so
openrecord is never installed or configured for the person developing it. Once:

```
sudo bash evals/lab/setup.sh
sudo -iu orlab claude      # then /login
```

When the login expires (a trial fails with "OAuth session expired"), log in again the same way.
`evals/lab/refresh.sh` rebuilds openrecord from this checkout and installs it for `orlab` only; flows that run
the binary, such as `impact-review`, need it.
