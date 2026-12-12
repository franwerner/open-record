# Why every record and JSON file carries a hash

<!-- summary: Why every record and JSON file in the store carries a hash stamped by the binary. -->

## Context

Everything in the store is trustworthy only because the binary validates before it writes. A file
changed outside the binary — by hand, by a script, by an agent — bypasses that, and nothing would notice:
the change reads exactly like a legitimate one. The detection must not depend on git history or on any
particular agent harness.

## Decision

Every record's frontmatter ends with `body-hash`, the SHA-256 of the body only, and every JSON file the
binary writes inside `.openrecord/` carries the same idea under the field `hash`. Both are **stamped by
the tool, never written by hand**: a record is re-stamped on every edit, even one that touches only its
title, description or status. `validate` reports any file whose content no longer matches its stamp.

One formula covers every JSON file, so no later file type has to invent its own: the value is serialized
with its `hash` field cleared, hashed, and the hash is written as the last key. Verifying a file also
requires it to be byte-for-byte what the binary would write for the parsed value. That second step is
not optional: parsing drops any key the format does not declare, so a field added by hand would vanish
before the digest is recomputed and the file would pass on the hash alone. Since the binary is the only
writer and always writes the same bytes for the same value, any byte it would not have written means
something else wrote the file.

**A writer refuses rather than re-stamping.** Before touching a record or a registry, the writer checks
the existing stamp. On a mismatch it refuses and leaves the file byte-for-byte as it was. The only way out
is to restore the original content (typically with git), never to force a re-stamp.

**Read-only commands are unaffected.** Navigating, searching and rendering keep working against a file
with a missing or mismatching hash: reading it does not launder a tamper the way writing over it would.
Only `validate` and a writer refuse.

Run files are stamped and checked by the commands that read them, but `validate` does not walk them:
they are local working data, not records, so an old or corrupt run never blocks validating records that
have nothing to do with it.

## Alternatives considered

- **Recompute the hash over whatever is on disk before each write.** Rejected: it would silently re-stamp
  a hand-edit into a hash that matches again, which is exactly what the mechanism exists to catch.
- **Rely on git to detect edits.** Rejected: detection would depend on history and on someone looking at
  it; the hash makes a change detectable from the file alone.

## Consequences

- A person editing by hand is always detected after the fact, never blocked (see
  [the-guard-blocks-agents.md](the-guard-blocks-agents.md) for blocking agents).
- A tampered file blocks every write to it until it is restored; there is no override.
- The formula is fixed: any change to serialization would invalidate every stamped file.

## Related

- [the-guard-blocks-agents.md](the-guard-blocks-agents.md)
- [checks-and-sandbox-registries.md](checks-and-sandbox-registries.md)
- [Check a record is still true](../flows/check-a-record-is-still-true.md)
- [The `hash` formula](../reference/store-layout.md#hash), [`body-hash`](../reference/record-decision.md#body-hash)
- [`validate`](../reference/cli-store.md#validate)
