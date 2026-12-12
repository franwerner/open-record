# Check a record is still true

<!-- summary: Checking a record still holds: validation, checks, sandboxes and compliance against the code it governs. -->

You are in this flow when you need to trust a record: before leaning on it heavily, after code it
governs changed, after a record was written next to others it could contradict, or when CI asks whether
the store is sound. A record can be wrong in four different ways, and each has its own check: it is
malformed or was edited by hand; its checks no longer pass; nobody has looked at its code since it
changed; or what it says is no longer true of the code or of the other records. openrecord answers the
first three mechanically. The fourth is reading, and a skill does it.

## Flow

```mermaid
flowchart TD
    R["A record you need to trust"] --> V["validate: well-formed, and not edited by hand?"]
    V --> |"Errors"| FIX["Fix through the binary; a hand-edit is a person's to restore or re-stamp"]
    V --> |"Clean"| CS["compliance status: unknown, up_to_date, outdated or blocked, and possibly stale?"]
    CS --> CR["check run and sandbox run: do the declared checks still pass?"]
    CR --> J{"Is what it says still true?"}
    J --> AU["openrecord-audit: against the code it governs, claim by claim"]
    J --> RC["openrecord-reconcile: against the records it could contradict"]
    AU --> C{"A contradiction?"}
    RC --> C
    C --> |"No"| OK["Trust it"]
    C --> |"Yes"| P["Report both sides and stop: which one is wrong is a person's call"]
    P --> E["Edit the record in place, or fix the code through a run"]
```

```mermaid
stateDiagram-v2
    state "Body matches its stamped hash" as Stamped
    state "Body no longer matches its stamped hash" as Drifted
    [*] --> Stamped: record write stamps the hash of the body
    Stamped --> Stamped: record edit re-stamps it
    Stamped --> Drifted: the file is edited by hand
    Drifted --> Drifted: validate reports it and repairs nothing
    Drifted --> Stamped: the next record edit re-stamps the body as it now stands
```

```mermaid
stateDiagram-v2
    [*] --> unknown: no compliance yet
    unknown --> up_to_date: run task done writes implemented or adopted
    up_to_date --> outdated: the record is edited
    outdated --> up_to_date: run task done writes implemented or verified
    up_to_date --> blocked: run gap add blocks a task covering it
    unknown --> blocked: run gap add
    blocked --> up_to_date: the task is done
    blocked --> outdated: the record is edited and was fulfilled before
    blocked --> unknown: the record is edited and was never fulfilled
```

### 1. Is it well formed? (`validate`)

`validate` walks the whole store, or one level of it, and reports every problem with a stable code and
a severity: a missing section, a component that names a directory that no longer exists, a branch
anchored to a step the flow does not have, a check whose justifying decision disappeared, a test
annotation pointing at a scenario that does not exist. It also catches a hand-edit: every record carries
a hash of its body, and every configuration file a hash of its content, and a file changed outside the
binary no longer matches. `validate` repairs nothing. It exits non-zero on any error, so it works as a
pre-commit hook or a CI gate without a second mode. Exact syntax and every finding:
[`validate`](../reference/cli-store.md#validate).

`validate` never checks that a record is **true** — only that it is well formed. Nothing in a record's
body is machine-checkable by design.

### 2. Has anybody looked since it changed? (`compliance status`)

Each record's compliance is the history of the runs that checked its code against it. Its state is
recomputed every time, from that history and the record's current body:

- **unknown** — never checked. The normal state for a project just adopting openrecord.
- **up to date** — the last check was against the record as it stands now.
- **outdated** — the record was edited since its last check.
- **blocked** — work on it stopped on a question only a person can answer.

On top of any known state, a record is flagged **possibly stale** when code owned by its own component
changed — committed or not — since its compliance was last recorded. It is a prompt to look again, never
a verdict. Asked about a set of files, it reports only the records that govern them. Exact syntax:
[`compliance status`](../reference/cli-verify.md#compliance-status).

Compliance is written only by runs: re-checking a record is the same flow as implementing it, a run
whose task covers the record (see [implement under a run](implement-under-a-run.md)). A clean re-check
records **verified** and clears the flag.

### 3. Do its checks still pass? (`check run`, `sandbox run`)

The project declares which commands verify which records, and how to bring up an environment for the
checks that need one. `check run` runs those commands — every check that covers the records governing a
set of files, or one check by name — and its exit code is the verdict. A check that needs a running
environment gets it brought up once, and torn down afterwards even when something fails. Exact syntax:
[`check run`](../reference/cli-verify.md#check-run), [`check add`](../reference/cli-verify.md#check-add).

`sandbox run` brings up an environment, makes it do real work, and tears it down, so its output can be
read against the decisions it observes or the quality targets it approximates. Its exit code only says
the cycle completed; whether the output "looks fine" is judgement. Exact syntax:
[`sandbox run`](../reference/cli-verify.md#sandbox-run).

Tests say which scenario they cover with a `@record:` annotation in a comment. `validate` reports an
annotation pointing nowhere; finishing a run task refuses if a scenario lost its last annotated test.
See [`@record:` annotations](../reference/record-decision.md#annotations).

### 4. Is it still true of the code? (`openrecord-audit`)

The audit skill starts from one record a person names — never a whole level, since a sweep nobody chose
is a list nobody reads. It lists what the record claims, finds the code it governs through the declared
surfaces, reads that code whole, and gives one verdict per claim with a file and a line: **holds**,
**contradicted**, or **unverifiable** — the code does not speak to it, which is not drift; a record can
be mostly *why* and still be healthy. If the declared directories no longer exist, it stops and says
there is nothing to audit against. It writes nothing.

### 5. Does it agree with the other records? (`openrecord-reconcile`)

The reconcile skill also starts from one record — by default the one just written — because comparing
every record against every other does not scale. It builds a small neighbourhood three ways: the
records filed beside it (`map`), the declared crossing between specs and the decisions of the
components they name (`component owners`), and records that say the same thing in other words
(`search`). The crossing matters most: a spec and a decision can contradict each other without sharing
a word. A finding is a pair of **accepted** records with the sentence from each that cannot both be
true; a `pending` record settles nothing, so it never contradicts. It writes nothing.

The consult skill does a free version of the audit on its own: having already read the records that
govern a file about to change, it says whether each is still true of that file.

### 6. Resolve a contradiction

Neither skill resolves anything. A person decides which side is wrong:

- The code is wrong — fix it through a run.
- The decision no longer holds — edit it in place: the new choice replaces the old one, the old one
  moves into its alternatives, git keeps the history. There is no superseded status.
- The question is deliberately open — mark the record `pending`, which constrains nothing.
- The contradicting work belongs to another component — write a separate record there; a decision never
  spans components.

See [write a record](write-a-record.md) for the edit itself.

## Related

- Records are written by: [Write a record](write-a-record.md).
- Compliance is written by: [Implement under a run](implement-under-a-run.md).
- Reconcile's neighbourhood uses: [Find what governs a change](find-what-governs-a-change.md).
- Hand-edits by an agent are stopped by: [Guard a session](guard-a-session.md).
- Why: [Integrity hashes](../rationale/integrity-hashes.md),
  [Compliance is computed](../rationale/compliance-is-computed.md),
  [Checks and sandbox registries](../rationale/checks-and-sandbox-registries.md),
  [Annotations are comments](../rationale/annotations-are-comments.md),
  [Two kinds of record](../rationale/two-kinds-of-record.md).
- Exact data: [Verification commands](../reference/cli-verify.md),
  [Store commands](../reference/cli-store.md), [Decision record format](../reference/record-decision.md),
  [Store layout](../reference/store-layout.md).
