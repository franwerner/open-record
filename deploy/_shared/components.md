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

A component follows a **real boundary** in the code, never a feature. One question decides it: **can this
part be changed and shipped on its own, with everything else reaching it only through a contract?** If
yes, it is a component. If not, it belongs to the component it ships with.

| Structure | Components |
| --- | --- |
| A monolith, modular or not | One. Its modules share code, database and deployment, even when a test keeps them behind interfaces |
| A frontend and a backend | Two: they meet only at the API |
| Services | One per service |
| Functions deployed separately | One per group that ships together and shares its data, not one per function |
| A core with plugins | A plugin is its own component when it uses only the core's public API and is versioned or installed apart; otherwise it is part of the core |

How the code is arranged inside one of these — by layer, by feature, hexagonal — never makes a component:
that is a decision filed under its `structure` concern.

**A feature or module is a group, not a component.** File its records one level below the concern,
`decisions/<component>/<concern>/<module>/`, created with `openrecord level add`, so the store stays easy to
walk. A rule the whole component shares stays directly under the concern.

Splitting one application by feature hides rules: `impact` hands over only the components that contain the
files being changed, so a rule filed under `orders` never reaches a change in `inventory`, though both are
the same program and the rule binds both.

**What crosses a boundary is a contract**: write it as a spec naming both components
(`--components api,web`), and `impact` lists it for work on either side.

**A component follows directories.** One that follows a theme ("everything about refunds", spread over
several folders) owns no file `impact` can map, so its records never reach the work that touches them.

**With several components, rules every part stands on go in a `root` component over `.`.** Where secrets are kept, how services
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
the parts of the project are; if they hesitate, ask what parts are shipped separately, and
how they talk to each other. Propose what you would declare in one line, and declare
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
