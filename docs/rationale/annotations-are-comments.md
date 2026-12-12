# Why the link from a record to its verifying code is a comment

<!-- summary: Why the link from a record to the code that verifies it is an `@record:` comment in the code, not a store entry. -->

## Context

A record relates to code in three ways. The code that it governs is reached through the components a
record belongs to. The tool that enforces it is declared in the checks registry. The third — which test,
linter rule or script tries to verify one record, or one scenario of a spec — needs a link too. Without
it, coverage, "what breaks if I delete this test" and a plan's definition of done all collapse.

## Decision

The code that verifies a record carries an `@record:` annotation naming that record, optionally with an
anchor for one scenario or transition. It is never written in the store at all: the binary finds it by
scanning the repository's text.

- It is not a mapping from a record to a file. A test, a linter rule, a configuration file or a script
  says *this is what I try to verify*; production code carries no annotation, because nothing about it
  executes a check.
- The scan covers the files git tracks plus new untracked ones, minus ignored files, because a file git
  does not track can vanish without anyone being warned. Nothing under the store is scanned, and no
  markdown file is, since documentation examples are not real annotations and a record's own prose is
  never where its verification lives.
- A broken annotation is reported at the annotation's own location, because the annotating file is what
  has to be fixed.
- A scenario with no annotation naming it is never an error. It is pending work: a record can be
  well-formed and unverified at the same time, and those are different facts.

Writing the annotation is a rule of the implementing flow, not human discipline: whoever writes the test
writes the annotation. It states what the test **intends** to cover; whether it actually does is
judgement, for review.

## Alternatives considered

| Option | Against it |
| --- | --- |
| **A comment** (chosen) | Adds to the code something that is not code, but it is explicit and lives in the test. |
| A naming convention for tests | Just as dependent on the target, and more fragile: renaming the test silently breaks the link, with nothing to detect it. |
| Executable specs (Gherkin-style) | Heavier: the spec itself would have to be parseable as a test. |
| No link, audited by an agent | Not deterministic. |

## Consequences

- Test code carries comments that are not code.
- The link survives a test rename, and a broken target is detected by validation.
- An annotation proves intent, never coverage.

## Related

- [checks-and-sandbox-registries.md](checks-and-sandbox-registries.md)
- [compliance-is-computed.md](compliance-is-computed.md)
- [Check a record is still true](../flows/check-a-record-is-still-true.md)
- [Write a record](../flows/write-a-record.md)
- [`validate`](../reference/cli-store.md#validate), [`impact`](../reference/cli-find.md#impact)
