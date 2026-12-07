# Reading a record

You read a record's body — its file, `.openrecord/<path>` — only after openrecord handed you that path in
this session. Where `openrecord protect` is installed, the guard denies any other read, from the Read and
Grep tools and from shell commands alike.

## What you may read

- **What `openrecord search` served you** (`records`), never what it discarded.
- **What `openrecord impact` returned**, for a record or for `--files`: every record its output names.
  Not the record you asked it about — that one you need from somewhere else on this list.
- **The records in an open run's plan** (`openrecord run status <run>`), from any session, while the
  run is open. A subagent of a run reads its task's records this way.
- **A record the person named by its path** in their message (`decisions/…` or `specs/…`, with or
  without `@` or `.md`).

Subagents share your session: what you were handed, they may read too.

## What you never do

- Search a folder of records yourself: `grep -r`, `rg` or `find` over `.openrecord/`, a glob of record
  files, the Grep tool on a records folder. That is what `search` is for.
- Read a record you only saw listed: `openrecord map`, `ls` and the Glob tool show paths, they hand
  nothing over. To read one, search for it, for instance limited to that level:
  `openrecord search --for <level> --context "<why you need it>"`.

## When a read is denied

The reason names what hands the record over. Run that command — usually a `search` whose `--context` says
what you need — and read what it serves. When the record is one the person has in mind, ask them to
name it by its path.
