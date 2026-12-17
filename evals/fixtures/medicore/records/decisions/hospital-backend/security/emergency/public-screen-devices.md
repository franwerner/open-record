title: Public waiting screen served only to registered devices
description: The public waiting-room screen is a separate read-only endpoint serving ticket, colour and status, reachable only from registered screen devices on the hospital network, with no staff login.
serves: specs/rule/emergency/public-waiting-screen.md
depends-on: decisions/hospital-backend/security/public-screen-devices.md
---
## Context

The waiting-room screen runs unattended in a public space and must never reveal who is waiting.

## Decision

- The ED waiting-room screen follows the core public-screen decision: a separate, read-only endpoint that returns only ticket number, ESI colour and status.
- It answers only to registered screen devices on the hospital network. There is no staff login on the screens.

## Alternatives

- **Staff login on the screens.** Rejected: an unattended logged-in session in a public room is a larger risk than a device that can only read three fields.

## Consequences

- Even a stolen or misused screen device can read nothing but ticket, colour and status.
- Device registration and revocation must be managed.
- Verification: a test that the endpoint returns no other field, and refuses unregistered devices.
