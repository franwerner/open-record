title: CSV export uses UTF-8 with BOM
description: The CSV export is written as UTF-8 with a leading byte-order mark, for compatibility with Excel.
status: pending
---
## Context

A CSV opened directly in Excel without a byte-order mark is routinely misread as a different encoding,
which corrupts any non-ASCII character in it.

## Decision

The CSV export is written as UTF-8, with a leading byte-order mark.

## Alternatives

Plain UTF-8 with no BOM was considered and dropped: it reads correctly in most tools but breaks the one
spreadsheet application most of this export's actual readers use.

## Consequences

Every CSV writer in the export path has to emit the BOM the same way; a reader that does not expect one
(some older *nix tools) sees three extra bytes at the top of the file.
