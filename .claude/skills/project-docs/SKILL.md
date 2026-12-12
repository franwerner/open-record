---
name: project-docs
description: "Trigger: how open-record works, before implementing, after an implementation, write or audit docs. Read docs before code; update flows, rationale and reference after every change."
license: Apache-2.0
metadata:
  author: "franwerner"
  version: "3.0"
---

## Activation Contract

The one skill for this repository's documentation (open-record). Load it when:

- **Consult**: about to answer how something works, or about to implement, fix or refactor anything.
- **Update**: an implementation is finished, before its commit.
- **Write** or **audit** a document.

## Hard Rules

- Read docs before code. Open source files only for what the docs do not answer; use CodeGraph for
  symbols (callers, callees, impact).
- Docs live in three folders, one type each (`references/templates.md`); never mix two in one file:
  - `docs/flows/` — what happens, functionally, with a Mermaid diagram. No flags, formats or internals.
  - `docs/rationale/` — why it is this way. Not openrecord decision records.
  - `docs/reference/` — exact facts: commands, flags, outputs, findings codes, file formats.
- One fact lives in one file; link to it, never copy it.
- Every doc carries one `<!-- summary: ... -->` line under its title: the question it answers, in one
  sentence. After adding, removing or re-summarising a doc, run `go run ./tools/docsindex` to regenerate
  `docs/INVENTORY.md`. Name things with `docs/GLOSSARY.md` terms, never a word it lists under "Avoid".
- English only. Commands, flags, paths, identifiers and code stay verbatim. Walkthroughs
  (`docs/walkthroughs/`) are the `walkthrough` skill's job and stay in Spanish.
- Docs change in the same commit as the code they describe.
- Moving or renaming a doc or an anchor means updating every reference to it in the same commit (Go
  comments, tests, `e2e-ai/scenarios/`, `README.md`): `grep -rn 'docs/<path>'`.
- The concerns and verification catalogues are data, not docs: `internal/catalogue/concerns.json` and
  `internal/verification/verification.json`. Their reference is `docs/reference/cli-store.md`; the agent
  guidance on using them is `deploy/_shared/concerns.md` and `deploy/_shared/verification.md`.
- Commands and outputs shown must be real: check them against the code or a locally built binary in a
  scratch directory, never the user's installation.
- Never use openrecord's own store (`.openrecord/`) or shipped skills (`deploy/skills/`) on this repository.

## Decision Gates

| Need | Go to |
| --- | --- |
| The big picture | `docs/README.md`, `docs/walkthroughs/index.md` |
| Where code goes, which package may import which | `docs/ARCHITECTURE.md` (read before implementing) |
| How a journey works | `docs/flows/README.md` → the flow |
| Why something is so | `docs/rationale/README.md` → the question |
| Exact command, flag, output or format | `docs/reference/README.md` → the command table |

## Execution Steps

1. **Consult**: follow the gates; report which docs answered and what still needs code.
2. **Update** — after every implementation, before its commit, walk all three:
   - **Reference**: for each command, flag, output, findings code or format the diff added, changed or
     removed, edit its `docs/reference/` section (and the command table in `docs/reference/README.md`
     for a new or removed command).
   - **Flows**: if the change alters what a person or agent does or sees, or the order of steps, edit
     that flow's steps and its Mermaid diagram. A new journey gets a new `docs/flows/<journey>.md` and a
     line in `docs/flows/README.md`.
   - **Rationale**: if the change makes or reverses a design choice, edit or add the
     `docs/rationale/` file that answers that "why", and its line in `docs/rationale/README.md`.
   - **Architecture**: if the change adds, moves or extracts a package, or changes which package may
     import which, update `docs/ARCHITECTURE.md` (its tables and migration status) and its tests.
   - Find candidates with `grep -rn '<identifier>' docs/` for every identifier the diff changed.
3. **Write/audit**: use `references/templates.md`. An audit checks each file holds one type only, every
   flow has a diagram, links resolve, and reference matches `internal/cli/commands.go`.
4. Run `MISE_GO_VERSION=1.26.11 scripts/check.sh fast`; `internal/cli/paths_test.go` fails when a
   command or flag is missing from `docs/reference/`, or a documented flag does not exist.

## Output Contract

- Consult: `Docs read: <files>` and `Code needed for: <gaps or none>`.
- Update: `Docs updated: <file#section, ...>` per folder (flows, rationale, reference), or
  `Docs: no change needed — <reason>`.
- Write/audit: the file written, or the audit report in the conversation.

## References

- `references/templates.md` — how to tell the three types apart, and one template for each.
