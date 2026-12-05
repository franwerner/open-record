---
title: Staff permissions come from roles
description: Staff get permissions only through a fixed set of roles; there are no per-person permissions.
status: accepted
serves: [specs/rule/staff-permissions.md, specs/flow/change-a-staff-role.md, specs/flow/invite-a-staff-member.md]
body-hash: 275ef6488439e488d5d65aabaf7add37f3bf97b592b77732ac9ad916b684b6e7
---

## Context

The back office is used by the people who run the store: the owner, people who manage the catalog and
settings, @actor:support-agent handling orders and refunds, and @actor:warehouse-staff receiving and
picking stock. The store has about 25 staff members. Each back-office action moves money, changes what
is sold, or reveals personal data, so who may do what has to be easy to answer for any person, and an
audit has to be able to say why someone could do something.

## Decision

Staff get permissions **only through one role each**, from a fixed set defined in code:

- `owner` — everything, including transferring ownership and deleting staff accounts. Exactly one
  staff member has it.
- `manager` — catalog, prices, coupons, shipping and store settings, webhooks, API keys, staff
  invitations and role changes for `support`, `warehouse` and `viewer`.
- `support` — orders, cancellations, returns, refunds and store credit within
  specs/rule/refund-limits.md, and reading the profiles of @actor:customer accounts.
- `warehouse` — stock receipts, counts, transfers, picking and packing.
- `viewer` — read-only access to orders, catalog and reports, without contact details.

What each role may do is listed in specs/rule/staff-permissions.md. @actor:merchant in the records is
a staff member with `owner` or `manager`; @actor:support-agent has `support`; @actor:warehouse-staff
has `warehouse`.

- Every back-office endpoint names the one permission it needs; the check reads the staff member's
  current role on every request, so a role change applies to the next request.
- A new role or a change to a role's permissions is a code change, reviewed and released like any
  other.
- Every role change is written to the staff audit log with who made it, when, and the old and new role.

## Alternatives

- **Per-person permissions.** Rejected: 25 people times about 40 permissions drift into states nobody
  can explain, and an audit would have to read each person's list.
- **Roles plus per-person overrides.** Rejected: the overrides become the real model within months.
- **Roles editable in the back office.** Rejected: a `manager` could build a role with refund power,
  and roles would differ between environments.

## Consequences

- A person who needs one permission outside their role gets a wider role or none; there is no
  in-between.
- Adding a role needs a release.
- Answering "who can refund" is one query on the role column.
