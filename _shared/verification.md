# Using the verification catalogue

The verification catalogue ships inside the `openrecord` binary. It is a guide to **how anyone would
know the code still does what a record says**. Every record makes a claim; ask how it would be checked
while you write it, so the claim comes out verifiable instead of "fast" with no threshold or
"hexagonal" with no rule that could ever fail. Walked against a real store, the same entries also show
which records are missing a way to be verified, instead of leaving it silently assumed.

## Pick the key by what you are writing

| Writing | Key | Example |
| --- | --- | --- |
| A functional spec | its type and aspect | `flow/main-flow`, `lifecycle/transitions`, `rule` |
| A `quality` spec | its attribute | `latency`, `accessibility` |
| A decision | its concern and topic | `security/rate-limiting` |

```
openrecord verification flow/main-flow     # one entry
openrecord verification --gate quality     # the keys of one gate, when you have no key yet
openrecord verification                    # the vocabulary (gates, landings, classes) and every key
```

Each prints JSON. Ask for the one entry you need rather than the whole catalogue.

## Read an entry

- **`record_must_say`** — what the record has to state for a check to be able to fail. Write the record
  so it says that.
- **`mechanism`** — the kind of check that would catch a violation.
- **`lands`** — when it is checked: `on-change`, `pre-merge`, `pre-release`, `production` or `manual`.
- **`class`** — how far a tool gets on its own: `full-check`, `partial-check+audit` or `manual-only`.
  Report it as it is: a `partial-check+audit` or `manual-only` result is never presented as "it passed".
  A `class_note`, when present, qualifies the class for that entry.
- **`examples`** — examples only. The catalogue names no tool to use; choosing one is a decision the
  person makes about their project. Suggest an approach if they have not named one, never pick it.

## What no mechanism proves

True for every entry, and worth keeping in mind when you report a check as passed:

- **The absence of bugs.** A test shows that errors exist; it never shows that none do.
- **That a spec is correct.** Every mechanism checks the code against the spec. Nothing checks the spec
  against what was actually needed.
- **The absence of vulnerabilities.** A scan finds the vulnerabilities it knows to look for.
