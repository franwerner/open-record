title: Public screens served only to registered devices
description: Every public screen (ED waiting room, surgical family screen) reads a separate read-only endpoint with only its allowed fields, answering only registered screen devices on the hospital network, with no staff login.
serves: specs/rule/emergency/public-waiting-screen.md specs/rule/surgery/family-waiting-screen.md
---
## Context

Public screens run unattended in public spaces and must never reveal who is being treated. First settled for the ED, then promoted for every public screen.

## Decision

- Each public screen reads its own read-only endpoint that returns only the fields its rule allows.
- Endpoints answer only registered screen devices on the hospital network. There is no staff login on the screens.

## Alternatives

- **Staff login on the screens.** Rejected: an unattended logged-in session in a public room is a larger risk than a device that can only read a few fields.

## Consequences

- Device registration and revocation must be managed.
- Verification: a test per endpoint that it returns no other field and refuses unregistered devices.
