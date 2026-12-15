title: Non-urgent notifications through an in-app inbox; email only for non-clinical messages
description: A core notification inbox serves staff-web and nurse-mobile for all non-urgent notifications, kept 90 days; email carries only non-clinical administrative messages; clinical alerts stay in-app plus push.
serves: specs/rule/core/notification-channels.md
depends-on: decisions/hospital-backend/runtime/clinical-alerts-push.md
---
## Context

Dozens of specs notify someone. Only clinical alerts had a decided channel.

## Decision

- core provides one notification inbox used by every module, shown in staff-web and nurse-mobile, with an unread badge; items are kept 90 days.
- Email is used only for non-clinical administrative messages (published shift rotas, account notices).
- Clinical alerts keep the in-app plus push channel.

## Alternatives

- **Email for notifications.** Rejected for anything clinical.

## Consequences

- Modules never send email or push directly; they call core.
- Inbox items are deleted after 90 days; they are notices, not part of the clinical record.
- Verification: import rules so only core sends email or push.
