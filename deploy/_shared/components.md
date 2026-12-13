# Declaring components

What a component is, how to choose them, and how to declare one. Every skill that declares or rewords a
component follows this file.

## What a component is

A component is a declared surface: a set of repository directories, with a title and a description. It
is the first folder of every decision (`decisions/<component>/<concern>/...`) and what a spec names in
`--components`. A file belongs to the component whose declared directory is the longest match for its
path; `openrecord impact --files` lists the records of **every** component whose directory contains
the file, not only the most specific one.

## Choosing them

The project chooses how to group, as long as each component follows real directories:

- **An app or a deployable**: `apps/web`, `apps/mobile`, a CLI.
- **A service**: `services/billing`, in a system of several services.
- **A module of one app**: `src/payments`, in a monolith split by domain.

Projects mix them, and any mix works. What does not work is a component that follows a theme rather than
a directory ("everything about refunds", spread over several folders): `impact` cannot tell which files
it owns, so the records filed under it never reach the work that touches them.

**Rules every part stands on go in a `root` component over `.`.** Where secrets are kept, how services
talk to each other, how the database is migrated, how logs treat personal data — a rule that governs
code in every component is filed under a component whose path is the whole repository:

```
openrecord component add root \
  --path . \
  --title "The whole repository" \
  --description "Rules every part of the project stands on, and the tooling, CI and configuration at the top level. Descend here for cross-cutting technical choices."
```

Because `impact` lists the records of every component whose directory contains a file, the root's records reach
the work on any file. A general rule filed under a narrower component reaches only the files under it,
and the rest of the project finds it only through a search over the whole store.

## Naming them

**Never propose a name.** Detecting which directories hold source is mechanical, but naming a surface is
not, and the names become the vocabulary every scope is expressed in from then on. Ask the person what
the parts of the project are; if they hesitate, ask what parts change for different reasons, or what a
new contributor would need explained separately. Propose what you would declare in one line, and declare
it only once the person agrees.

## Declaring one

```
openrecord component add api \
  --path src/api \
  --title "API" \
  --description "The HTTP surface. Descend here if you touch endpoints or request/response contracts."
```

`--title` and `--description` are both required, and both are the person's words. The description says
**when a reader should descend here**, in this project's terms: it is a routing instruction for someone
who does not yet know where their work belongs, not a definition.

**Rewording one is `component edit`, never a hand-edit.** The title and description live in
`decisions/<id>/INDEX.md`, which only the binary writes; read it to show the current wording, change it
only with:

```
openrecord component edit api \
  --description "The HTTP surface. Descend here if you touch endpoints, the payment webhook, or presigned-URL issuance."
```

`--title` works the same way; give either one or both. There is no `--path` there: moving what a
component owns is a separate, riskier decision than its wording.
