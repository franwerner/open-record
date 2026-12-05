---
title: State-changing requests need a CSRF token
description: Every state-changing request from the storefront carries a CSRF token tied to the session.
status: accepted
depends-on: [decisions/accounts/security/server-side-sessions.md]
body-hash: 7dfb81ce2375214b72bddbbdead8548cba1a532d28cb323da0d9e896334b543d
---

## Context

The storefront and back office authenticate with a session cookie
(decisions/accounts/security/server-side-sessions.md). A browser sends that cookie with any request to
the site, including one triggered by another site's form or script, so a malicious page could change
an address, place an order or, in the back office, issue a refund on behalf of a logged-in person.
`SameSite=Lax` stops cross-site `POST` in current browsers, but not in all the browsers that still
reach the storefront, and not for requests from a compromised subdomain.

## Decision

Every **state-changing request from the storefront and the back office carries a CSRF token tied to
the session**:

- The token is 32 random bytes generated when the session is created, stored in the session record and
  replaced whenever the session id is replaced (at login and second-factor verification).
- A visitor without a login, such as a @actor:guest filling a cart, gets an anonymous session record that
  holds only a CSRF token; it is replaced at login.
- Pages render the token in a `<meta name="csrf-token">` tag; the storefront script sends it in the
  `X-CSRF-Token` header, and plain HTML forms in a hidden `_csrf` field.
- Every `POST`, `PUT`, `PATCH` and `DELETE` with a session cookie is checked with a constant-time
  comparison. A missing or wrong token answers `403` with the code `csrf_token_invalid`, and the
  request has no effect.
- `GET`, `HEAD` and `OPTIONS` never change state, so they need no token.
- The public API authenticates with API keys in a header, not cookies, and is exempt.
- `SameSite=Lax` stays on as a second layer.

## Alternatives

- **Rely on `SameSite` cookies only.** Rejected: older browsers and same-site subdomains are not covered.
- **Double-submit cookie without server state.** Rejected: the session is already server-side, so a
  stored token costs nothing, and double-submit is weaker against subdomain cookie injection.
- **Check `Origin` and `Referer` only.** Rejected as the sole defence: some proxies and privacy settings
  strip them; it is kept as a log signal.

## Consequences

- Every form and script call must include the token; a page cached across sessions would carry a stale
  one, so pages with forms are never cached at the CDN for logged-in sessions.
- A session that expires while a form is open makes its submission fail with `403`; the storefront
  reloads the page and keeps the entered values.
