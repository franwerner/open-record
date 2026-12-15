# Reviewing a stored search

Every `openrecord search`, and every `openrecord impact --files` given a task, is stored under the `id`
its output names, and its review is not optional: every record served (`records` in a search or in
`impact --for-review`, `served` in a ranked impact) gets a verdict before you act on what was found. What each verdict
means for the work at hand is the calling skill's to say; how the review is done is the same everywhere.

## Decide from the part

`impact --for-review` gives each record its `title` and `description` instead of a part: decide from
those two, the same way, and open nothing first.

Each record in `records` carries `part`: the section of that record closest in meaning to whichever
of your `--question` values it matches best — its title and description, one `##` section, or one `### Scenario:` — whole, with
`line`, the line of the file it starts at. Every served record has one, whether a literal hit, a
semantic hit or the ranking alone served it.

```json
{ "path": "decisions/api/security/rate-limits/at-the-gateway.md",
  "part": { "line": 14, "text": "## Decision\n\nRequest limits are applied at the gateway..." } }
```

Read the part and give the record its verdict. There is nothing to open first. Mark one record per
call, and give every verdict a one-line reason:

```
openrecord review mark <id> <path> --verdict governs|contradicts|unrelated --reason "<one line>"
```

The reason says, from the part, why the record governs the change, why it contradicts it, or why it is
unrelated — the rule it sets, or what it is about instead. It is for whoever reads the review later:
`openrecord review status <id>` shows it next to the verdict. Without a reason, with a blank one or with
one that spans lines, the mark is refused and nothing is stored; the binary checks that a reason is
there, never whether it is right. Marking again replaces the earlier verdict and its reason.

## Read the file once it is marked

A record you mark `governs` or `contradicts` becomes yours to read: `.openrecord/<path>`, with `<path>`
exactly as `search` gave it. Until then its file is denied, so the verdict always comes from the part
first. When the part cannot settle it, give the verdict the part supports; when reading the whole record
shows it was wrong, mark it again — `unrelated` takes the read back. Read it whole when you are going to
change it or rely on it in full. Before the first read, read `{{OPENRECORD_SHARED}}/reading-records.md`:
it says which records you may read.

A `discarded` record carries no part and is never yours to read, whatever you mark it. When one looks
worth a second look, search again with what makes it interesting in `--context`; it never counts toward
completing this search.

## Finish

`openrecord review status <id>` exits 0 only once every served record has a verdict. Do not move on —
report, write, or present anything as checked — while it exits non-zero.
