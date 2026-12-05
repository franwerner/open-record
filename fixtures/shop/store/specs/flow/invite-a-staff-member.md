---
title: Invite a staff member
description: "A merchant invites a person by email to join the store's staff with a role."
status: accepted
components: [accounts]
initiated-by: [merchant]
body-hash: e0e8867791d5c149237dfb37d35b05bc4c20cfd3d2c5bdb1fa26844869808ff2
---

## Purpose

A @actor:merchant brings a new person into the back office with exactly one role, by an emailed
invitation that only that person can accept (decisions/accounts/security/roles-for-staff.md).

## Main flow

1. The @actor:merchant opens Staff in the back office and chooses "Invite".
2. The @actor:merchant enters the person's name, email and one role: `manager`, `support`,
   `warehouse` or `viewer`.
3. The platform checks the @actor:merchant may grant that role and that no staff member or pending
   invitation has the email.
4. The platform creates a pending invitation with a token valid for 7 days, stored as a hash, and
   queues the invitation email.
5. The invited person opens the link and sets a password that meets specs/rule/password-policy.md.
6. The invited person sets up TOTP with an authenticator app and saves the 10 recovery codes.
7. The platform creates the staff member with the invited role and logs them in to the back office.
8. The platform writes "invitation accepted" to the staff audit log and notifies the inviting
   @actor:merchant by email.

## Branches

- **[3] A `manager` tries to invite an `owner` or another `manager`** → refused with "Only the owner can
  grant this role"; only the `owner` grants `manager`, and `owner` is never granted by invitation.
- **[3] The email already belongs to a staff member or a pending invitation** → refused with "This person
  is already on the staff or invited".
- **[5] The link is older than 7 days, was revoked or was already used** → the page says the invitation
  is no longer valid and to ask for a new one.

## Edge cases

- The email may belong to a @actor:customer account; the staff member is a separate account with its
  own password (decisions/accounts/data/customers-and-staff-apart.md).
- "Resend" issues a new token and invalidates the old one; "Revoke" invalidates it with no new one.
- At most 20 invitations can be pending at once.
- Until step 7 the person has no access to anything.

## Scenarios

### Scenario: invitation accepted

- **GIVEN** an `owner` who invites `marta@example.com` as `support`
- **WHEN** Marta opens the link within 7 days, sets a password and sets up TOTP
- **THEN** a staff member with role `support` exists and the audit log records the acceptance

### Scenario: manager cannot invite a manager

- **GIVEN** a @actor:merchant with role `manager`
- **WHEN** they invite someone as `manager`
- **THEN** the invitation is refused and nothing is sent

### Scenario: expired invitation

- **GIVEN** an invitation sent 8 days ago
- **WHEN** the invited person opens the link
- **THEN** no staff member is created and the page asks them to request a new invitation
