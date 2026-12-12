# Reviewing a stored search

Every `openrecord search`, and every `openrecord impact --files` ranked against a task, is stored under
the `id` its output names, and its review is not optional: every record served (`records` in a search,
`served` in a ranked impact) gets a verdict before you act on what was found. What each verdict
means for the work at hand is the calling skill's to say; how the review is done is the same everywhere.

## Decide from the part

Each record in `records` carries `part`: the section of that record closest in meaning to whichever
of your `--question` values it matches best — its title and description, one `##` section, or one `### Scenario:` — whole, with
`line`, the line of the file it starts at. Every served record has one, whether a literal hit, a
semantic hit or the ranking alone served it.

```json
{ "path": "decisions/api/security/rate-limits/at-the-gateway.md",
  "part": { "line": 14, "text": "## Decision\n\nRequest limits are applied at the gateway..." } }
```

Read the part and give the record its verdict. There is nothing to open first:

```
openrecord review mark <id> <path> --verdict governs|contradicts|unrelated
```

Marking again replaces the earlier verdict.

## Read the file when the part is not enough

When the part cannot settle the verdict, or the record is one you are going to change or rely on in
full, read the record's own file: `.openrecord/<path>`, with `<path>` exactly as `search` gave it. Before
the first read, read `{{OPENRECORD_SHARED}}/reading-records.md`: it says which records you may read.

A `discarded` record carries no part and is not yours to read. When one looks worth a second look,
search again with what makes it interesting in `--context`; it never counts toward completing this
search.

## Finish

`openrecord review status <id>` exits 0 only once every served record has a verdict. Do not move on —
report, write, or present anything as checked — while it exits non-zero.
