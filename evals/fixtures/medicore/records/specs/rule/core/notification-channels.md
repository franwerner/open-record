title: Notification channels
description: Clinical alerts go in-app plus push; other notifications go to an in-app inbox in staff-web and nurse-mobile, kept 90 days with an unread badge; email only for non-clinical administrative messages.
components: hospital-backend staff-web nurse-mobile
---
## Purpose

Specs say "X is notified" in many places. This rule says how, so every module notifies the same way.

## Rule

| Kind | Channel |
|---|---|
| Clinical alert (NEWS2, rapid response, critical result, escalations named as alerts) | in-app plus push to the hospital phone, as already decided |
| Other notification ("is notified", "is flagged to") | the user's in-app notification inbox in staff-web and nurse-mobile |
| Non-clinical administrative message (published shift rotas, account notices) | email |

- Inbox items are kept 90 days; unread items show a badge count.
- Nothing clinical is ever sent by email.

## Scenarios

### Scenario: held dose notice

- **GIVEN** a @actor:nurse holds a dose and the prescriber is to be notified
- **WHEN** the dose is held
- **THEN** the item appears in the prescriber's inbox and the unread badge increases

### Scenario: kept 90 days

- **GIVEN** an inbox item 91 days old
- **WHEN** the inbox is opened
- **THEN** the item is no longer shown

### Scenario: no clinical email

- **GIVEN** a missed dose notification
- **WHEN** it is sent
- **THEN** it goes to the inbox and no email is sent

### Scenario: rota by email

- **GIVEN** a published shift rota
- **WHEN** staff are notified
- **THEN** they receive an email
