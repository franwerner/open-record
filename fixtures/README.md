# Fixtures

A fixture is a project described only by openrecord records, kept here as sources so it can be rebuilt
anywhere: in a scratch directory for a measurement, or in the lab user's home for a real agent session.
Its records are never written by hand into a store: `scripts/fixture.py` writes them through
openrecord's own commands, so every record is validated and hash-stamped exactly as for any user, and
the result is laid out like any project that uses openrecord.

| Fixture | Project | Records | Used by |
| --- | --- | --- | --- |
| `openrecord-docs` | openrecord itself: `docs/rationale/` as decisions, `docs/flows/` split into specs | 33 | `tools/embedbench` (its 47 labelled queries) |
| `shop` | Shopfront, a hypothetical e-commerce platform ([README](shop/README.md)) | 199 | measurements on a store of realistic size; later, code generated from its records |

## Building one

```bash
scripts/fixture.py list
MISE_GO_VERSION=1.26.11 scripts/fixture.py build shop --into /tmp/shop
MISE_GO_VERSION=1.26.11 scripts/fixture.py check shop     # while writing records
```

`build` creates the directory (it must not exist, or be empty), runs `git init`, creates every
component's directory with a `.keep` file, then runs `component add`, `actor add`, `level add` and
`record write` for every record, and `validate`. The result is `<dir>/.git`, `<dir>/.openrecord/` and
the component directories, so every command works from inside it (`openrecord map`, `search`,
`impact`, `run start`…). It prints a `FAIL` line per record the binary refused, with its findings, a
`WARN` line per warning, and a summary; it exits non-zero on any failure, any `TODO` body, or a store
that does not validate.

`check` does the same in a temporary directory it removes afterwards, and gives every body that is
still `TODO` a valid placeholder, so the records already written can be validated while the others are
not.

Without `--openrecord <binary>`, the binary is built from this checkout; with it, the given binary is
used. The lab user cannot read this repository, so a fixture for a lab session is built by the developer
and copied into the lab user's home, where it keeps working as a project of its own:

```bash
dir=$(mktemp -d) && chmod 755 "$dir"
MISE_GO_VERSION=1.26.11 scripts/fixture.py build shop --into "$dir/shop"
sudo -n -u orlab cp -r "$dir/shop" /home/orlab/shop
```

Every command runs with `CLAUDE_CONFIG_DIR` pointed at a temporary directory: building a fixture never
writes Claude Code configuration (see `CLAUDE.md`).

## The format

```
fixtures/<name>/
  project.json          {"name", "components": [{"id", "path", "title", "description"}],
                         "actors": [{"id", "kind", "description"}]}
  records/<store path>  one source per record
  README.md             what the project is, and what its records must agree on
```

A source is `key: value` header lines, a line that is only `---`, and the record's body:

```
title: Adding to cart reserves nothing
description: Stock is not reserved when an item is added to a cart; it is reserved only when checkout starts.
serves: specs/flow/add-to-cart.md
depends-on: decisions/inventory/domain-logic/reservations-expire.md
---
## Context
...
```

The keys are the flags of `record write`: `title`, `description`, `components`, `initiated-by`,
`qualifies`, `serves` and `depends-on`, the last five space-separated. The status is always `accepted`.
Levels are created from the records' directories with their default title and description, so a fixture
files its records only under catalogue concerns and the five spec types. Records are written functional
specs first, then quality specs, then decisions, each after the decisions it depends on, so every
relation names a record that already exists.

## Adding a fixture

Create `fixtures/<name>/project.json` and its `records/`, write each source with a `TODO` body first if
the outline comes before the prose, and run `scripts/fixture.py check <name>` until it reports no
`FAIL`. A lifecycle always keeps two warnings, `unreachable-state` on its first state and
`dead-end-state` on each terminal one: `validate` has no notion of start or end states, and they are
never silenced by inventing transitions.
