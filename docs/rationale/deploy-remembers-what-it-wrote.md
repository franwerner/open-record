# Why deploy keeps a manifest, trusts it only inside the target, and follows symlinks

<!-- summary: Why deploy keeps a manifest of what it wrote, trusts it only inside the target, and follows symlinks. -->

## Context

`deploy` installs the skills, subagents and shared files the binary carries into a Claude Code
configuration directory, usually the user's own `~/.claude`. That directory is not openrecord's: it also
holds the user's own skills and agents and other tools' files. A later build may rename or drop a
skill, and a skill that stays on disk keeps being loaded by Claude Code.

## Decision

- **A manifest in the target.** `deploy` records in `.openrecord-emitted.json`, inside the target, every
  file it wrote and the hash of what it wrote. The next deploy removes a file only when this build no
  longer ships it and it still has that hash; a file edited since is kept. A file no deploy wrote is never
  looked at unless this build ships a file at that path, which it then writes.
- **Trusted only for paths under the target.** An entry that is absolute, empty or climbs out of the target with `..`
  is never read or removed, whatever its hash: the manifest is a plain JSON file anyone can edit, and
  editing it must not be enough to make `deploy` delete a file elsewhere.
- **Symlinks are followed.** A target, or a directory inside it, may be a symlink — the usual way a
  dotfiles repository is linked into `~/.claude`. `deploy` writes through it, and removes through it a
  file it wrote there and no longer ships, because that file is the one the person's setup actually
  uses.

## Alternatives considered

- **Delete and recreate the whole directory on every deploy.** Rejected: it would also delete the user's
  own skills and agents, and anything another tool put there.
- **Never remove anything.** Rejected: a renamed or dropped skill would stay loaded forever.
- **Refuse to remove, or to write, through a symlink.** Rejected: a symlinked `skills/` directory is a
  legitimate setup, and refusing would leave its dropped skills on disk (or break deploy entirely). The
  attack it would stop needs someone to both plant a symlink inside the target and forge a manifest
  entry with the exact hash of the file behind it; whoever can do that can already delete the file.

## Consequences

- Deploying twice in a row changes nothing, and a dropped skill disappears on the next deploy.
- A hand-edited manifest can make `deploy` forget a file (it is then left on disk), never delete one
  outside the target through a path.
- A symlink placed inside the target is trusted: files reached through it are written and removed as if
  they lived in the target.

## Related

- [`deploy`](../reference/cli-claude-code.md#deploy)
- [set up a project](../flows/set-up-a-project.md)
