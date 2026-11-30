# Why the code is split by feature, with ports only for the outside world

## Context

`internal/cli` grew to hold three things at once: the command-line adapter (arguments in, JSON out),
the product's use cases (runs, the guard, compliance, impact, search) and its infrastructure (git and
shell processes, HTTP polling, writes to Claude Code settings, the clock). Nothing separated them:
every command was a function of the output streams and two paths, and called git, the store and
`time.Now()` directly. Features called each other's internals freely, and the hooks and the run
execution depended on each other in both directions. The consequence was that a use case could only be
tested by building the binary, and adding a feature meant reading most of `cli` to know what it would
touch.

## Decision

The code is organised **by feature**: each part of the product (`runs`, `verify`, `governance`,
`guard`, …) is one package holding its use cases and the rules they apply, so the folder names say
what the product does. `cli` keeps only the adapter work, `store` keeps the `.openrecord/` files, and
the outside world is reached through adapters under `internal/infra/`.

Inside a feature, the layers are **files, not packages**: domain types and rules, a `ports.go` with the
interfaces the feature needs, and one file per use case. **Ports exist only for the outside world**
(processes, network, clock, process environment, files outside the store), because that is what made
the use cases untestable; code inside the module is called directly.

Dependencies only point down, and the few feature-to-feature uses are listed explicitly in
[../ARCHITECTURE.md](../ARCHITECTURE.md), where every rule a machine can check has a test.

## Alternatives considered

- **Generic layers (`domain/`, `app/`, `adapters/`) across the whole module.** Rejected: in Go each
  folder is a package, so generic layers become a few very large packages whose names say nothing about
  the product, and a new feature has to touch all of them.
- **The same layers as sub-packages inside every feature.** Rejected up front: everything crossing
  between them has to be exported and import cycles have to be designed around, with no gain over
  keeping IO out of domain files. A feature that grows large may still move its pure domain into one
  sub-package.
- **Interfaces for everything, including the store.** Rejected: the store is this module's own code and
  is fast to use in tests through a temporary directory; an interface would add indirection without
  making anything testable that is not already.
- **Only splitting `cli` into sub-packages, without ports.** Cheaper, and rejected: the folders would
  look ordered but use cases would still need the binary to be tested, and nothing would stop features
  mixing again.

## Consequences

- Use cases can be tested with fakes of a handful of ports, instead of only through `e2e/`.
- A new feature is a new package plus a row in the architecture tables; existing features are not
  touched unless the dependency table says they are used.
- The migration happens in steps, each behaviour-preserving, so for a while some features live in their
  package and others still in `cli`; [../ARCHITECTURE.md](../ARCHITECTURE.md) says which.
- The compiler does not stop a use-case file from doing IO inside its own package; the architecture
  tests do.

## Related

- [../ARCHITECTURE.md](../ARCHITECTURE.md)
- [a-format-not-a-framework.md](a-format-not-a-framework.md)
