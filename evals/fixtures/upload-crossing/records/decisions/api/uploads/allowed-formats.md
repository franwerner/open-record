title: Only images and plain documents are accepted
description: An upload is accepted only when its format is on the allow-list; PDF is not on it yet.
---
## Context

Accepting an arbitrary file format widens what has to be scanned, rendered and stored safely.

## Decision

An upload is accepted only when its format is on an explicit allow-list, checked before it is stored.

## Alternatives

Accepting anything and sniffing the content type after the fact was considered and dropped: it means
storing the file before anything has judged whether it should have been accepted at all.

## Consequences

Adding a new accepted format means changing this decision and the allow-list it describes, not just the
upload handler.
