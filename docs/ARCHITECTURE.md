# Architecture

<!-- summary: How the code is laid out: layers, features, which package may import which, where new code goes, and the tests that enforce it. -->

How the code of `openrecord` is laid out, which package may depend on which, and where new code goes.
Read this before implementing anything. The reasons behind the layout are in
[rationale/layered-by-feature.md](rationale/layered-by-feature.md); what the product does is in
[flows/](flows/README.md) and [reference/](reference/README.md).

The layout was reached in behaviour-preserving steps, listed in [Migration](#migration); every rule below
holds today.

## The layers

```
cmd/openrecord            main: calls cli with the arguments and the output streams
internal/cli              adapter: arguments in, use case called, JSON out; builds the real adapters
internal/<feature>/       use cases and the rules they apply, one package per feature
internal/check, annotation             shared rules that span several store files
internal/projectenv       shared: the project's .openrecord/.env merged with the process environment
internal/store            the .openrecord/ files: types, load/save, per-file rules
internal/catalogue, verification       shipped data (concerns, verification catalogue)
internal/finding, frontmatter          shared building blocks with no dependencies
internal/infra/*          adapters to the outside world: processes (git, shell), network (Jev, embeddings, URL probes), clock, files
deploy/                   what `openrecord deploy` installs: skills, agents, _shared
tools/<tool>/             deterministic checks and development tools for this repository's own code, never shipped: may import internal packages, never imported by them
evals/                    the product measured with AI agents, every session as the lab user orlab (evals/README.md): cases, fixtures, the lab, the harness (Go: evals/harness/, evals/cmd/eval), its local results database and the UI over it (TypeScript: evals/ui/, served by `eval ui`); never shipped, never imports internal/ or cmd/ (but evals/tools/): it drives the binary as orlab
evals/tools/<tool>/       measurements of the product's internal mechanisms (chunking, serving) that need its packages directly: the one part of evals/ that may import internal/; never imported by it
```

| Layer | Holds | Never |
| --- | --- | --- |
| `cli` | Parsing arguments and flags, calling one use case, writing its result as JSON, mapping errors to findings; building the real adapters and passing them to the use cases (the composition root): a feature's whole `Deps` and the wrappers that make an adapter fit a port live in `deps.go` and `*_deps.go`; a command that needs one adapter value (`git.Runner{}` for `impact` and `validate`, the Jev and embeddings clients for `search`, the reviewer's launcher for `impact --for-review`, the vector cache directory for `search` and `embeddings status`) builds it in its own file | Business rules, or writing a file itself — directly or through `projectenv`, the embeddings client or `emit` — outside the composition root; the one exception is `cli.go` keeping `.openrecord/.env` out of git (`projectenv.EnsureIgnored`) around every command |
| Feature | The use cases of one part of the product and the rules they apply; the interfaces (ports) it needs from the outside world | Importing `cli`, another feature above it, or starting a process itself |
| Shared rules | `check`: every structural rule about the store, including the ones that cross files (relations, components, actors, compliance); `annotation`: finding `@record` mentions in the repository's files. Every feature may use them | Use cases, or reaching the outside world: what they need from it (the git file listing) is a port their caller passes in |
| `store` | Reading and writing each `.openrecord/` file, its types, and rules that concern one file alone (its schema, its hash) | Use cases, rules that span several files, processes |
| Data | `catalogue` (concerns.json) and `verification` (verification.json), embedded and decoded | Interpreting the data for a use case |
| `projectenv` (shared) | Merging `.openrecord/.env` with the process environment into explicit values | Reading the environment on a feature's behalf; features receive the values |
| Base | `finding` (the one error type), `frontmatter` | Depending on anything in this module |
| Adapters | Running git (`infra/git`), `sh -c` (`infra/shell`), probing a URL (`infra/httpprobe`), the wall clock (`infra/clock`), reading and writing Claude Code settings files (`infra/claudeconfig`), creating the directory a run's worktree goes in (`infra/dirs`), Jev over HTTP (`infra/jev`), an embeddings endpoint over HTTP and its vector cache (`infra/embeddings`, which imports `infra/jev` for the rule an endpoint override follows), a Claude Code session with no tools and nothing of the user's, for the reviewer (`infra/claudesession`), reading, writing and removing files under a deploy target and saving its manifest (`infra/emit`; which files to write, overwrite, remove or keep is `setup`'s rule); each `infra` package also offers a value (`git.Runner`, `shell.Runner`, `httpprobe.Client`, `clock.System`, `claudeconfig.Files`, `dirs.Local`) that satisfies a feature's port | Deciding what to do: they only do what a caller asks |

## Features

| Package | Commands | Status |
| --- | --- | --- |
| `records` | `record`, `component`, `actor`, `level`, `validate` | **done** |
| `governance` | `impact`, `map`, `diagram` | **done** |
| `search` | `search`, `review` | **done** |
| `verify` | `check`, `sandbox`, `compliance`, `concerns`, `verification` | **done** |
| `runs` | `run …` (all but `run guard`), `workspace` | **done** |
| `guard` | `run guard …`, `hook …`, `protect` | **done** |
| `setup` | `deploy`, `jev status`, `embeddings status` | **done** |

Every feature has its own package; `internal/cli` keeps only adapter work.

Inside a feature, layers are files, not sub-packages:

```
internal/runs/
  ports.go       the interfaces this feature needs: Git, Shell, Clock, Dirs, and Deps
  start.go       a use case: func Start(d Deps, in StartInput) (StartOutput, error)
  roadmap.go     a use case (Roadmap) and the pure ordering it applies
  strings.go     small helpers with no IO
  *_test.go      domain tests, and use-case tests with fakes of the ports
```

A feature that grows too large may move its pure domain into one sub-package (`runs/model/`); never
split a feature into `domain/`, `app/` and `ports/` packages up front.

## Dependency rules

1. Dependencies point down only: `cli` → features → shared rules → `store` → data → base. Adapters are called through ports.
2. A feature may use another feature only where this table allows it, and never both ways:

   | Feature | May use |
   | --- | --- |
   | `runs` | `verify`, `governance` |
   | `guard` | `runs` |
   | `verify` | `governance` |
   | `governance` | `search` |
   | every other | none |

3. A feature talks to the outside world only through the interfaces in its own `ports.go`; `cli`
   builds the real adapters and passes them in (it is the composition root; the wrappers that adapt
   one to a port live in its `deps.go` and `*_deps.go` files). Ports exist for the outside world
   (processes, network, clock, process environment, writes outside `.openrecord/`), never for code
   inside this module. A port may also carry facts about the outside tool that its adapter owns —
   a model's name, a pinned release, the binary it runs — because the feature cannot import the adapter
   to read them. Reading the repository's own files (fingerprinting a changed file,
   checking a worktree still exists) is done directly: a test points it at a temporary directory, so a
   port would add nothing.
4. Only `internal/infra/…` starts processes.
5. `deploy/` holds exactly what `openrecord deploy` installs; nothing else goes there, and nothing
   there names a path of this repository.

## Where new code goes

- **A new command of an existing feature**: its use case in that feature's package, its argument
  parsing and output in `internal/cli`, and a line in `internal/cli/commands.go`.
- **A new feature**: a new `internal/<feature>/` package, a row in the tables above, and its rules in
  the dependency table.
- **A new outside dependency** (a binary, a service): an adapter under `internal/infra/`, and a port in
  each feature that needs it.
- **A new `.openrecord/` file**: its type and load/save in `internal/store`.
- **A check of this repository's own code** (no AI): a test next to the code, or a tool in `tools/`.
- **A new eval** (the product measured with an agent, run again after changes): a case file of data under
  `evals/cases/<role>/`, in the one case format: steps with checks, run once per trial or over a list of
  examples in variants; a new way of exercising the product with no agent is a new flow in
  `evals/harness/flows/` (a file and a line in `flows.go`), which an `ask` step names; a new step type or
  aspect goes in `evals/harness/workflow/`, which reads, runs and reports cases, and what every case shares
  (locating, sessions, the grader of found records, recorded runs) in `evals/harness/`; storing runs in `evals/harness/results/`, the UI's server in `evals/harness/server/`, and the UI itself in `evals/ui/`. Eval code drives the
  `openrecord` binary as orlab and never imports `internal/`. A measurement of one of the product's internal
  mechanisms with no agent (how records are chunked, what `search` serves), which needs its packages directly,
  is a tool in `evals/tools/<tool>/`: the one part of `evals/` allowed to import `internal/`, because it
  measures a mechanism, not the product as it ships. Code a fixture's project holds goes in its
  `files/` tree (`evals/fixtures/<name>/files/`), and the checks it starts with in its `project.json`, declared
  with `check add`; `evals/fixtures/` is a Go module of its own, so that code is
  never built or linted as this repository's. See `evals/README.md`.
- **A new end-to-end test**: in `e2e/<feature>/`, the package of the feature whose commands it drives
  (`cli/` for what holds for every command), with helpers two packages share in `e2e/harness/`; see
  `e2e/README.md`.

## Enforced by tests

| Rule | Test |
| --- | --- |
| 4 — only adapters start processes: nothing else under `internal/` or `cmd/` imports `os/exec` or calls `os.StartProcess` or `syscall.Exec`/`ForkExec` | `TestOnlyInfraAdaptersStartProcesses` in `architecture_test.go` |
| 5 — nothing `deploy` installs (skills, subagents, shared files) names a repository path | `TestDeployedFilesNameNoPathOfThisRepository` in `internal/cli/paths_test.go` |
| 1 — nothing imports `cli` | `TestNothingImportsCli` in `architecture_test.go` |
| evals test the product as a black box: nothing under `evals/`, tests included, imports `internal/` or `cmd/`, but `evals/tools/`, which measures internal mechanisms | `TestEvalsImportNothingOfTheProduct`, `TestAnImportOfTheProductUnderEvalsIsCaught` and `TestEvalsToolsMayImportTheProduct` in `architecture_test.go` |
| 1 — every package under `internal/` is placed in a layer (a new one fails until it is) | `TestEveryInternalPackageHasALayer` in `architecture_test.go` |
| 1 — base, data, `store`, shared rules and adapters import only layers below them | `TestDependenciesPointDown` in `architecture_test.go` |
| 2 — a feature imports only the features its row allows | `TestFeaturesImportOnlyAllowedFeatures` in `architecture_test.go` |
| 1, 3 — shared rules, data, `store` and base import no adapter (anything under `internal/infra/`, `os/exec`, `net/http`) | `TestSharedPackagesReachNoAdapter` in `architecture_test.go` |
| 2, 3 — a feature imports no adapter (`os/exec`, `net/http`, anything under `internal/infra/`) | `TestFeaturesReachTheOutsideWorldOnlyThroughPorts` in `architecture_test.go` |
| 3 — a feature never reads the process environment (`os` or `syscall` `Getenv`, `LookupEnv`, `Environ`, …, under any import name) | `TestFeaturesNeverReadTheEnvironment` in `architecture_test.go` |
| `cli` writes no file: no `os` or `ioutil` write call, no `Save`, and no write of `projectenv`, the embeddings client or `emit` (`EnsureIgnored`, `Write`, `Remove`, `SaveManifest`, and `Embed` — which fills the vector cache — by method name) outside its `*_deps.go` files, except `EnsureIgnored` in `cli.go` | `TestCliWritesNoFile` in `architecture_test.go` |
| 3 — features and shared packages never read the clock (`time.Now`, `Since`, `Sleep`, …) | `TestFeaturesAndSharedPackagesNeverReadTheClock` in `architecture_test.go` |
| 3 — a feature writes outside `.openrecord/` only through a port | not machine-checked (a path is only known at run time); reviewed |
| Domain files of a feature do no IO; use-case files do it through ports | not machine-checked (a file's role is a convention, not a package); reviewed |

## Migration

| Step | What | Status |
| --- | --- | --- |
| 1 | Processes only through `internal/infra/git`, `internal/infra/shell` and `internal/qmd` (now `internal/infra/qmd`, step 8); this document | done |
| 2 | `governance` | done |
| 3 | `verify` | done |
| 4 | `runs` and `guard` together: the helpers both used (open task, sessions, outside-task changes, main checkout) live in `runs`, so `guard` uses `runs` and never the other way round; Claude Code settings files behind `infra/claudeconfig` | done |
| 5 | `records`, `search`, `setup`; `records` only touches `.openrecord/` (its one port, `Git`, it hands to `check` for the annotation scan, added in step 6), `search` reaches qmd, Jev and the clock and `setup` reaches qmd, Jev and the deploy target through ports | done |
| 6 | `store` keeps persistence and per-file rules: the run state machine had already moved in step 4, and pruning stale session photos moves to `runs`; the stored-search lifecycle (`internal/review`) joins `search`; `annotation` stops running git and receives a `Git` port from its caller, through `check` | done |
| 7 | Tests for rules 1-3: features read no environment and import no adapter, `cli` writes no file; `guard` gets its own `Change` type instead of importing `emit`; `runs` creates the worktree's parent through a `Dirs` port and mirrors the store with `store.Mirror` | done |
| 8 | Every adapter under `internal/infra/` (`qmd`, `jev` and `emit` moved there); the deploy rule — what to create, overwrite, remove or keep — moves from `emit` into `setup`, which reaches the target through a `Target` port | done |

Every step keeps behaviour identical: command outputs are compared byte for byte with the previous
binary, and the end-to-end suite in `e2e/` does not change.

qmd, named in steps 1, 5 and 8, has since been removed — a behaviour change outside this migration:
`search` embeds records itself through `infra/embeddings`, and `setup`'s `qmd` commands gave way to
`embeddings status` ([rationale](rationale/search-needs-embeddings-and-jev.md)).
