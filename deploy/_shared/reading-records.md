# Reading a record

You read a record's body — its file, `.openrecord/<path>` — only after openrecord handed you that path in
this session. Where `openrecord protect` is installed, the guard denies any other read, from the Read and
Grep tools and from shell commands alike.

## What you may read

- **What you marked `governs` or `contradicts`** with `openrecord review mark`, in the review of an
  `openrecord search` or of a ranked `openrecord impact --files`. Serving a record does
  not hand it over: until you mark it so, it is not yours to read, and a discarded record never is.
  Marking it `unrelated` again takes it back.
- **What `openrecord impact --files --for-review` handed you** in this session, in either group.
- **The records in an open run's plan** (`openrecord run status <run>`), from any session, while the
  run is open. A subagent of a run reads its task's records this way.
- **A record the person named by its path** in their message (`decisions/…` or `specs/…`, with or
  without `@` or `.md`).

Subagents share your session: what you were handed, they may read too.

## What you never do

- Search a folder of records yourself: `grep -r`, `rg` or `find` over `.openrecord/`, a glob of record
  files, the Grep tool on a records folder. That is what `search` is for.
- Read a record you only saw listed: `openrecord map`, an unranked `openrecord impact` (a record's
  neighbourhood, or `--files` without `--context`), `ls` and the Glob tool show paths, they hand
  nothing over. To read one, search for it, for instance limited to that level:
  `openrecord search --for <level> --context "<why you need it>"`, or rank impact's own records with
  `--context` and `--question` (`{{OPENRECORD_SHARED}}/search.md`), and mark it from its `part`
  (`{{OPENRECORD_SHARED}}/review.md`).

## When a read is denied

The reason names what hands the record over. Run that command — usually a `search` whose `--context` says
what you need — mark what it serves from each record's `part`, and read the ones you marked `governs` or
`contradicts`. A served record you have not marked yet is denied too: mark it first. When the record is
one the person has in mind, ask them to name it by its path.
