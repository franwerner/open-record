# Why checks and sandboxes live in registries of their own

<!-- summary: Why checks and sandboxes live in registries of their own (`checks.json`, `sandbox.json`). -->

## Context

A record is prose: a decision states a choice in words, and nothing in it is executable. But a decision
is often enforced by a tool — a linter rule, an architecture check, a test suite — and some behaviour can
only be judged by watching the system run. Something has to say which command verifies which record, and
how to bring up an environment to observe the system, without turning a record into a script.

## Decision

### `checks.json`

A separate registry, next to the component and actor declarations, maps a command to the decision that
justifies running it and the group of records it enforces. The link is declared by the side that
depends — the check names the decision, never the other way round — the same split that relations
between two records already draw.

The boundary that keeps records free of anything executable is narrowed only this far:

- A command lives in the registry, never in a record's frontmatter or body.
- The registry only holds what a command can verify **deterministically**. Manual review and anything
  statistical or needing a real environment — load, an SLO, a person looking — are refused when a check is
  declared, and stay in a quality spec's verification line or in a record's own prose.
- The registry carries the same integrity hash as every other JSON file in the store, so it is no less
  trustworthy than the records it points at.
- Declaring or removing a check never runs anything. Which checks run, and when, belongs to the
  implementing flow or the project's own CI.

**No stage field.** Whether a check runs on just the touched files or over the whole project is read off
the command itself: a command with a files placeholder runs on what a change touched, one without runs
over the project.

**Hygiene checks weigh less.** A check that enforces no record — dead code, duplication, code health — is
accepted but does not count the same as one backed by a decision: otherwise it would reward optimizing
its own metric instead of meeting what was decided.

### `sandbox.json`

A third registry declares how to bring up an environment to observe the system running — never something
the binary brings up, exercises or tears down by itself; it only records the commands that would. A test
can pass while the real output shows something wrong (a swallowed error, a retry storm, a slow query) that
no exit code catches. One registry covers three uses, because all three are the same thing underneath — an
environment running long enough to produce real output, read by a person or an agent: the environment a
check needs, a local approximation of a quality scenario's threshold, and observing a decision against
real output.

It is named `sandbox` because `observability` and `runtime` are already names of concerns — folders a
project's own decisions are filed under. A registry sharing that name would leave an agent unable to tell
from the name alone what it was. `sandbox` names what it is: a disposable local stand-in for the real
system, never staging or production.

**An approximation, never a certification.** A load test against a sandbox detects a regression against
the previous run on the same machine and catches gross problems, but never stands in for the real number
a quality scenario names: the machine competes for CPU, there is no real network, and the dataset is small.

## Alternatives considered

- **Commands inside records.** Rejected: a decision would carry something executable, and records would
  stop being prose.
- **Registering manual or statistical verification as checks.** Rejected: a check must pass or fail
  deterministically.
- **A separate stage field per check.** Rejected: the command already says whether it needs the touched
  files.
- **Naming the environment registry `observability` or `runtime`.** Rejected: both are concern names, and
  one word cannot mean two things in the vocabulary an agent reads.

## Consequences

- A decision never names the tool that verifies it; finding its checks means reading the registry.
- What cannot be checked by a command has to be stated in prose or in a quality spec, and is verified by
  reading.
- A sandbox result only ever says "the trend held" or "it got worse".
- The registries are validated like everything else: a check whose decision disappeared, or whose
  configuration file or sandbox no longer exists, is reported as breakage, not only refused when added.

## Related

- [annotations-are-comments.md](annotations-are-comments.md)
- [integrity-hashes.md](integrity-hashes.md)
- [catalogues-ship-in-the-binary.md](catalogues-ship-in-the-binary.md)
- [Check a record is still true](../flows/check-a-record-is-still-true.md)
- [`check add`](../reference/cli-verify.md#check-add), [`check run`](../reference/cli-verify.md#check-run),
  [`sandbox add`](../reference/cli-verify.md#sandbox-add)
