title: No social login
description: Logging in with a third-party identity provider is not offered; it was considered and left out.
---
## Context

Logging in with Google, Apple or Facebook was proposed to shorten sign-up. The store already has
@actor:guest checkout, which accounts for 58% of first orders, so an account is not needed to buy.
Each identity provider would add a dependency at login, its own account-linking rules, and emails that
are not always real: Apple's private relay gives a per-app address, which breaks attaching orders placed as a @actor:guest
by email and makes support lookups by email fail.

## Decision

**Logging in with a third-party identity provider is not offered.** Every @actor:customer account has
an email and a password, verified by Shopfront (decisions/shopfront/security/accounts/verified-email-required.md),
with an optional TOTP second factor.

- No OAuth or OpenID Connect client is registered with any identity provider, and no provider's SDK
  is loaded on the storefront.
- The sign-up form asks only for an email and a password, which keeps it as short as social login would.
- Staff accounts are out of scope here: they are separate
  (decisions/shopfront/data/accounts/customers-and-staff-apart.md) and also use email, password and TOTP.
- The decision is reviewed if checkout as a @actor:guest falls below 40% of first orders, or if sign-up
  abandonment on the form exceeds 30% over a month.

## Alternatives

- **Google and Apple login next to passwords.** Rejected: two more login paths to secure and support,
  account linking when the same email exists with a password, and Apple's relay addresses.
- **Social login only, no passwords.** Rejected: an @actor:customer would lose access to the store with
  their provider account, and the store would depend on the providers' availability for every login.
- **Passwordless email links.** Rejected for now: every login would wait for an email to arrive, and
  the transactional email provider becomes part of the login path.

## Consequences

- Each @actor:customer has one more password to remember; password managers and the reset flow cover it.
- No provider outage or policy change can stop customers logging in.
- No personal data is shared with an identity provider, and none needs to be listed in the privacy notice.
