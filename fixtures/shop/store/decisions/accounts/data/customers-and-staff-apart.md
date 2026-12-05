---
title: Customers and staff are separate
description: Customer and staff accounts are separate tables and separate logins, even for the same email.
status: accepted
body-hash: 759a0088732ddf9fb291e8e0c5556b23d8549e7f3cd69070fe5852e0202f1cf7
---

## Context

Shopfront has two kinds of people who log in: @actor:customer accounts on the storefront, about
180,000 of them, and about 25 staff members in the back office. Their needs differ: staff must use a
second factor, have short sessions and roles that move money, while a @actor:customer has addresses,
saved cards, store credit and order history. Several staff members also buy from the store with the
same email address. A single account that is both buyer and staff would give a storefront session the
same identity that can issue refunds.

## Decision

Storefront and staff accounts are **separate tables and separate logins**, even for the same email:

- The accounts schema has `customers` and `staff_members`, with no foreign key between them. An email is
  unique within each table, not across both.
- Customers log in on the storefront and get `sf_session`; staff log in on the back-office host and get
  `sf_staff_session` (decisions/accounts/security/server-side-sessions.md). Neither cookie is accepted
  by the other side.
- A staff member who wants to buy signs up as a @actor:customer like anyone else; their staff role
  gives that account nothing.
- Each table has its own password, second factor, failed-login counter and status, so locking one does
  not lock the other.
- Staff accounts are created only by invitation (specs/flow/invite-a-staff-member.md); there is no
  public staff sign-up.
- Back-office actions record the staff member's id; storefront actions record the @actor:customer id. Audit
  trails never mix the two id spaces.

## Alternatives

- **One users table with a role column.** Rejected: one leaked storefront password or session would
  reach the back office, and every storefront query would have to exclude staff rows.
- **Promote a @actor:customer account to staff.** Rejected: it would give staff the storefront's weaker session
  rules, and removing someone from the staff would leave a half-staff account behind.
- **An external identity provider for staff only.** Rejected for now: 25 people do not justify running
  a second identity system; it can replace the staff table later without touching customers.

## Consequences

- A person who is both has two passwords and two logins.
- Shared code for hashing, throttling and sessions is written once and used with two tables.
- Reports that need "people" across both must join by email deliberately.
