---
title: Staff permissions
description: Which role may do what in the back office.
status: accepted
components: [accounts, catalog, orders, payments]
body-hash: 936109192dd6185e481173bca9f5c80a6ed1dfcebf40c01188e81ecf112b1f34
---

## Purpose

Which back-office actions each staff role may take. Roles are fixed in code and each staff member has
exactly one (decisions/accounts/security/roles-for-staff.md).

## Rule

| Action | owner | manager | support | warehouse | viewer |
| --- | --- | --- | --- | --- | --- |
| Create, edit, publish and archive products; edit prices; manage categories | yes | yes | no | no | no |
| Bulk import products | yes | yes | no | no | no |
| Manage coupons, shipping countries and store settings | yes | yes | no | no | no |
| View orders and account profiles with contact details | yes | yes | yes | no | no |
| View orders without contact details, catalog and reports | yes | yes | yes | yes | yes |
| Cancel orders, edit orders before shipping, approve returns | yes | yes | yes | no | no |
| Refund an order, within specs/rule/refund-limits.md | yes | yes | yes | no | no |
| Refund above the support limit | yes | yes | no | no | no |
| Issue store credit | yes | yes | yes | no | no |
| Receive, count, transfer, pick and pack stock | yes | no | no | yes | no |
| Configure webhooks, create and rotate API keys | yes | yes | no | no | no |
| Invite staff and change roles `support`, `warehouse`, `viewer` | yes | yes | no | no | no |
| Grant or remove `manager`, transfer ownership | yes | no | no | no | no |

- Exactly one staff member has `owner` at any time.
- Any action not in the table is refused to every role until it is added.
- A refused action answers `403` with `permission_denied` and is written to the staff audit log.
- Nobody may change their own role.

## Scenarios

### Scenario: support refunds within limit

- **GIVEN** a @actor:support-agent with role `support`
- **WHEN** they refund an order within the support refund limit
- **THEN** the refund is accepted

### Scenario: warehouse cannot refund

- **GIVEN** @actor:warehouse-staff with role `warehouse`
- **WHEN** they call the refund endpoint
- **THEN** the answer is `403` `permission_denied` and the attempt is in the audit log

### Scenario: support cannot change prices

- **GIVEN** a @actor:support-agent with role `support`
- **WHEN** they try to change a product price
- **THEN** the price is unchanged and the answer is `403`

### Scenario: viewer sees no contact details

- **GIVEN** a staff member with role `viewer`
- **WHEN** they open an order
- **THEN** the order's items and totals are shown, and the email, phone and address are hidden
