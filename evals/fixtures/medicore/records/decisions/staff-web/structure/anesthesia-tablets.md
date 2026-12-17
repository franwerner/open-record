title: Anesthesia quick entry as a responsive staff-web screen on rugged tablets
description: The anesthesia quick-entry screen is part of staff-web, used on 10-inch rugged Android tablets (Samsung Galaxy Tab Active) managed by MDM, one per OR; no separate app.
serves: specs/flow/surgery/record-anesthesia.md specs/quality/surgery/anesthesia-quick-entry.md
---
## Context

The @actor:anesthesiologist enters vitals every 5 minutes at the anesthesia station.

## Decision

- The quick-entry screen is a responsive staff-web screen; there is no separate app.
- It is used on 10-inch rugged Android tablets (Samsung Galaxy Tab Active), managed by the hospital MDM, one per OR.

## Alternatives

- **A separate tablet app.** Not chosen.

## Consequences

- staff-web must be usable on a 10-inch touch screen for this screen.
