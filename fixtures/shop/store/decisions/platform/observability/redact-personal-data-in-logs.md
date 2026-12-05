---
title: Personal data is redacted in logs
description: Emails, addresses, phone numbers and tokens are redacted before a log line is written.
status: accepted
serves: [specs/rule/personal-data-retention.md]
depends-on: [decisions/platform/observability/structured-logs-with-trace-ids.md]
body-hash: f973607db2b0450cef72788d99c1a5cd2534b95f7ed7d14569b7d97497a57141
---

## Context

Logs are read by every engineer, shipped to a third-party log store and kept 30 days
(`decisions/platform/observability/structured-logs-with-trace-ids.md`). Request payloads and error
messages routinely contain email addresses, postal addresses, phone numbers and session or reset
tokens. A token in a log is a working credential; an address in a log is personal data kept outside
any retention rule. One debugging session that logs a whole request body is enough to break both.

## Decision

Emails, addresses, phone numbers and tokens are redacted before a log line is written.

- Redaction runs inside the logger, on every line, after the fields are assembled and before
  serialisation; nothing reaches the output or the shipper unredacted.
- Fields are redacted by name: `email`, `phone`, `address`, `name`, `password`, `token`,
  `authorization`, `cookie`, `api_key`, `card` and anything ending in `_secret`. Their value
  becomes `[redacted]`.
- Free text (`msg` and error strings) is scanned for email addresses, phone numbers in E.164 or
  national formats, bearer tokens, API keys with the `sf_live_` prefix and card-like digit runs;
  matches are replaced by `[redacted:email]`, `[redacted:phone]` and so on.
- Ids are kept: account id, order id, API key prefix. They let an engineer find the record in the
  database, where access is controlled and audited.
- A test logs a fixture full of personal data through every logger and fails if any value
  survives.
- Request and response bodies are never logged whole, at any level.

## Alternatives

- **Rely on reviewers to keep personal data out.** Rejected: one missed line leaks data, and
  reviews do not see error messages from libraries.
- **Redact in the log store.** Rejected: the data would already have left the platform.
- **Encrypt personal fields in logs.** Rejected: whoever holds the key reads everything, and
  decryption tooling would be needed just to debug.

## Consequences

- Some debugging needs a database lookup by id instead of reading a value in a log.
- Pattern scanning costs about 20 µs per line, acceptable at our volume.
- Logs fall outside `specs/rule/personal-data-retention.md` because they hold no personal data.
