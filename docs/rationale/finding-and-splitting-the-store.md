# Why the store is found by walking up, and split in two

<!-- summary: Why the store is found by walking up from the working directory, and split into a versioned and an ignored part. -->

## Context

Commands run from anywhere inside a project — a subdirectory, a git worktree, another project's
directory. They need to agree on which store they read and write. Some of what lives under
`.openrecord/` must travel with the code (records, registries, compliance), and some is local working
state that must not be committed and must not be duplicated per checkout (runs, stored searches, the
project's keys).

## Decision

**The repository is found, not assumed.** An explicit repository argument is used exactly as given,
which is how a command reads another project's records. Without one, a command walks up from the working
directory to the nearest directory holding `.openrecord/`, so a command run from a subdirectory works on
the store at the root. The walk stops at the root of the git repository it starts in. With no store
found, the working directory itself is the repository, which is where the first component declared
creates one.

**Two roots: what is versioned, and what is not.** The versioned part of `.openrecord/` travels with the
code, so it is read from the repository found above. The part git ignores — runs, stored searches, the
project environment file — is local state, and a git worktree never carries it: from inside a worktree,
every command reads and writes it in the main checkout of the same repository. Outside a worktree both
roots are the same directory.

## Alternatives considered

- **Always use the working directory.** Rejected: a command run from a subdirectory would miss the store
  at the root.
- **Walk up without limit.** Rejected: a project with no store yet would find, and write into, an
  unrelated store above it — another project's, or one in the home directory.
- **Keep local state per checkout.** Rejected: a run, its tasks and its gaps would exist several times,
  once per worktree, and the project's keys would not be found from a worktree.

## Consequences

- A run, its tasks and gaps exist once, whichever checkout a command runs from, and the project's keys
  are found from either.
- A project nested inside another git repository's directory, with no store of its own, does not see the
  outer one; its first component creates its own.
- The local part depends on git's notion of a main checkout when worktrees are involved.

## Related

- [runs.md](runs.md)
- [Set up a project](../flows/set-up-a-project.md)
- [Store layout](../reference/store-layout.md)
- [Global rules](../reference/README.md)
