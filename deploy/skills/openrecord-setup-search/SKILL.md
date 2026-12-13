---
name: openrecord-setup-search
description: Make `openrecord search` work in a project — its OpenRouter key, and the two models it calls (embeddings for meaning, Jev for ranking). USE THIS SKILL once per project — when `openrecord search` fails with `embeddings-unavailable` or `jev-unavailable`, before the first search in a new project, or when the user asks to set up record search. This is setup, not searching; it runs once, not on every lookup.
---

# Make records findable by meaning

Literal search finds a record when you remember its wording. Search by meaning finds it when you know
the topic but not this project's words for it — which is the usual case, and the reason a record someone
wrote two years ago goes unfound.

`openrecord search` does both in one call. It needs one thing set up: an OpenRouter key. There is
nothing to install and nothing to index.

## What `search` sends, and where

`openrecord search` has no degraded mode: without the key, or when either model does not answer, it
fails outright and stores nothing. Both models are reached over OpenRouter with the same key:

- **The embeddings model** finds records by meaning. It receives the text of every scoped record — its
  title, its description and each of its sections and scenarios, never its frontmatter — and the
  `--question` values. The vectors it returns are kept in this project's `.openrecord/.embeddings/`, so
  a record that has not changed is never sent again.
- **Jev** ranks records against the task. It receives every scoped record's title and description and
  the `--context` text — never a record's body.

Both are disclosures about the user's records leaving their machine, and they are the user's call, not
yours: **say plainly what is sent, and ask before setting a key** on their behalf. A key the user already
set in their environment is their decision made; do not move it.

## Set it up

**1. See what is there.**

```
openrecord embeddings status
openrecord jev status
```

Each reports `api_key` (whether `OPENROUTER_API_KEY` is set — never its value), `reachable` (whether the
endpoint answered a minimal request; with no key, nothing is sent), and `sources`: for the key and the
endpoint override, whether it comes from `env`, `dotenv` or is `unset`. `embeddings status` also names
the vector cache (`cache_dir`) and how many vectors it holds (`cached_vectors`). Both exit non-zero
unless the key is present and the endpoint answered; `trouble` says what went wrong.

**2. Put the key where this project reads it.** Either the process environment, or the project's own
`.openrecord/.env`:

```
# .openrecord/.env
OPENROUTER_API_KEY=...
```

`.openrecord/.env` is git-ignored automatically the first time any openrecord command runs against a
declared store. A store is versioned and shared, so a key belongs in this file or the environment,
never in a record or in `components.json`. When both set the key, the process environment wins (useful
in CI, where there is no file to commit).

**3. Confirm it through openrecord.**

```
openrecord embeddings status
openrecord jev status
```

Both should report `api_key: true` and `reachable: true`, with `sources.key` naming where you put the key
(`dotenv` for the file). `unset` means the key is not where you think — fix that before going on.
`api_key: true` with `reachable: false` means the key or the network is the problem, not the setup:
`trouble` carries what the endpoint answered.

## The whole thing, in order

```
openrecord embeddings status   # key? endpoint answers? vectors cached?
openrecord jev status          # the same, for the ranking model
# ask, then: OPENROUTER_API_KEY in the environment or in .openrecord/.env
openrecord embeddings status   # api_key and reachable both true — exits non-zero otherwise
openrecord jev status          # api_key and reachable both true — exits non-zero otherwise
```

The first search afterwards embeds the whole scope it is given, so it takes longer than the next ones;
later searches only embed what changed. Worktrees of the same repository share the vectors.

## When a search fails

| Code | Meaning | Look at |
| --- | --- | --- |
| `embeddings-unavailable` | No key, or the embeddings request failed. | `openrecord embeddings status`; if the message names the sandbox, run the `openrecord` command on its own |
| `jev-unavailable` | The ranking request failed. | `openrecord jev status`; if the message names the sandbox, run the `openrecord` command on its own |

Neither leaves a partial result behind: a failed search serves nothing and stores nothing.

## What this does not do

It does not make search authoritative. **No search proves an absence** — coming back empty means you did
not find something, not that there is nothing there. Coverage still comes from reading the indexes with
`openrecord map`.

A `.openrecord/.qmd/` directory left by an older version of openrecord is no longer read by anything; it
can be deleted.
