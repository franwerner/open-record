---
title: Change a staff role
description: A merchant changes the role, and so the permissions, of a staff member.
status: accepted
components: [accounts]
initiated-by: [merchant]
body-hash: 74e41554c3946cc4864c0c7e62e76251d40707fc868b6f825f67f604c42d7970
---

## Purpose

A @actor:merchant moves a staff member to another role, which changes their permissions from their next
request (decisions/accounts/security/roles-for-staff.md).

## Main flow

1. The @actor:merchant opens the staff member's page in the back office.
2. The @actor:merchant picks the new role and sees the permissions it adds and removes, taken from
   specs/rule/staff-permissions.md.
3. The @actor:merchant confirms with their password.
4. The platform checks the @actor:merchant may grant the new role and may change this staff member.
5. The platform saves the new role and deletes the staff member's sessions, so they log in again under
   it.
6. The platform writes the change to the staff audit log: who, when, old role and new role.
7. The platform queues an email telling the staff member their role changed and to whom.

## Branches

- **[4] The @actor:merchant has role `manager` and the staff member is a `manager` or the `owner`, or the
  new role is `manager`** → refused with "Only the owner can make this change".
- **[4] The @actor:merchant tries to change their own role** → refused with "You cannot change your own
  role".
- **[2] The new role is `owner`** → the screen becomes "Transfer ownership": only the `owner` sees it, the
  current owner becomes `manager` in the same transaction, and both receive an email.

## Edge cases

- Choosing the role the staff member already has saves nothing and writes no audit entry.
- A request the staff member started before step 5 and that finishes after it is checked against the
  new role at its next permission check.
- Removing a staff member entirely is "Remove from staff", not a role; it deletes their sessions the
  same way.

## Scenarios

### Scenario: support promoted to manager

- **GIVEN** a staff member with role `support`
- **WHEN** the `owner` changes their role to `manager` and confirms with the password
- **THEN** the staff member's sessions are ended, the audit log records `support` → `manager`, and they can edit prices after logging in again

### Scenario: manager cannot promote to manager

- **GIVEN** a @actor:merchant with role `manager` and a staff member with role `warehouse`
- **WHEN** the @actor:merchant changes that role to `manager`
- **THEN** the change is refused and the role stays `warehouse`

### Scenario: own role unchanged

- **GIVEN** a @actor:merchant with role `manager`
- **WHEN** they try to change their own role to `viewer`
- **THEN** the change is refused and no audit entry is written
