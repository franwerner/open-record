# Architecture

How the code of `openrecord` is laid out, which package may depend on which, and where new code goes.
Read this before implementing anything. The reasons behind the layout are in
[rationale/layered-by-feature.md](rationale/layered-by-feature.md); what the product does is in
[flows/](flows/README.md) and [reference/](reference/README.md).

The layout is being migrated one step at a time (see [Migration](#migration)). Each section says what
holds **today** and what the **target** is; new code follows the target.

## The layers

```
cmd/openrecord            main: builds the real dependencies and calls cli
internal/cli              adapter: arguments in, use case called, JSON out
internal/<feature>/       use cases and the rules they apply, one package per feature
internal/store            the .openrecord/ files: types, load/save, per-file rules
internal/finding, frontmatter          shared building blocks with no dependencies
internal/infra/*, qmd, jev, emit       adapters to the outside world: processes, network, clock, files
deploy/                   what `openrecord deploy` installs: skills, agents, _shared
```

| Layer | Holds | Never |
| --- | --- | --- |
| `cli` | Parsing arguments and flags, calling one use case, writing its result as JSON, mapping errors to findings | Business rules, git, shell, network, writing files directly |
| Feature | The use cases of one part of the product and the rules they apply; the interfaces (ports) it needs from the outside world | Importing `cli`, another feature above it, or starting a process itself |
| `store` | Reading and writing each `.openrecord/` file, its types, and rules that concern one file alone (its schema, its hash) | Use cases, rules that span several files, processes |
| Base | `finding` (the one error type), `frontmatter` | Depending on anything in this module |
| Adapters | Running git (`infra/git`), `sh -c` (`infra/shell`), probing a URL (`infra/httpprobe`), the wall clock (`infra/clock`), reading and writing Claude Code settings files (`infra/claudeconfig`), qmd (`qmd`), Jev over HTTP (`jev`), writing bundles with a manifest (`emit`); each `infra` package also offers a value (`git.Runner`, `shell.Runner`, `httpprobe.Client`, `clock.System`, `claudeconfig.Files`) that satisfies a feature's port | Deciding what to do: they only do what a caller asks |

## Features

| Package | Commands | Status |
| --- | --- | --- |
| `records` | `record`, `component`, `actor`, `level`, `validate` | **done** |
| `governance` | `impact`, `map`, `grep`, `diagram` | **done** |
| `search` | `search`, `review` | **done** |
| `verify` | `check`, `sandbox`, `compliance`, `concerns`, `verification` | **done** |
| `runs` | `run …` except `run guard`, `workspace` | **done** |
| `guard` | `run guard …`, `hook …`, `protect` | **done** |
| `setup` | `deploy`, `qmd`, `jev` | **done** |

Every feature has its own package; `internal/cli` keeps only adapter work.

Inside a feature, layers are files, not sub-packages:

```
internal/runs/
  run.go         domain: types, states, transitions — no IO
  roadmap.go     domain: pure computation
  ports.go       the interfaces this feature needs: Git, Shell, Clock, ...
  start.go       a use case: func Start(deps Deps, in StartInput) (StartOutput, error)
  *_test.go      domain tests, and use-case tests with fakes of the ports
```

A feature that grows too large may move its pure domain into one sub-package (`runs/model/`); never
split a feature into `domain/`, `app/` and `ports/` packages up front.

## Dependency rules

1. Dependencies point down only: `cli` → features → `store` → base. Adapters are called through ports.
2. A feature may use another feature only where this table allows it, and never both ways:

   | Feature | May use |
   | --- | --- |
   | `runs` | `verify`, `governance` |
   | `guard` | `runs` |
   | `verify` | `governance` |
   | every other | none |

3. A feature talks to the outside world only through the interfaces in its own `ports.go`; `main`
   wires the adapters in. Ports exist for the outside world (processes, network, clock, files outside
   `.openrecord/`, process environment), never for code inside this module.
4. Only `internal/infra/…` and `internal/qmd` start processes.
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

## Enforced by tests

| Rule | Test |
| --- | --- |
| 4 — only adapters start processes | `TestOnlyInfraAdaptersStartProcesses` in `architecture_test.go` |
| 5 — skills name no repository path | `TestSkillsNameNoPathOfThisRepository` in `internal/cli/paths_test.go` |
| 1 — nothing imports `cli` | `TestNothingImportsCli` in `architecture_test.go` |
| 2 — a feature imports only the features its row allows | `TestFeaturesImportOnlyAllowedFeatures` in `architecture_test.go` |
| 3 — a feature imports neither `os/exec` nor `net/http` | `TestFeaturesReachTheOutsideWorldOnlyThroughPorts` in `architecture_test.go` |
| 1-3, the rest | added as each feature is extracted |

## Migration

| Step | What | Status |
| --- | --- | --- |
| 1 | Processes only through `internal/infra/git`, `internal/infra/shell` and `internal/qmd`; this document | done |
| 2 | `governance` | done |
| 3 | `verify` | done |
| 4 | `runs` and `guard` together: the helpers both used (open task, sessions, outside-task changes, main checkout) live in `runs`, so `guard` uses `runs` and never the other way round; Claude Code settings files behind `infra/claudeconfig` | done |
| 5 | `records`, `search`, `setup`; `records` needs no ports (it only touches `.openrecord/`), `search` reaches qmd, Jev and the clock and `setup` reaches qmd, Jev and the deploy target through ports | done |
| 6 | `store` keeps persistence and per-file rules; the run state machine moves to `runs` | pending |
| 7 | Tests for rules 1-3 | pending |

Every step keeps behaviour identical: command outputs are compared byte for byte with the previous
binary, and the end-to-end suite in `e2e/` does not change.
