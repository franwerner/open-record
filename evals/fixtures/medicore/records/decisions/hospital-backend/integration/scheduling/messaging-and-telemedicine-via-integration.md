title: Messaging gateway and telemedicine platform reached through the integration engine
description: Scheduling publishes reminder and offer events to Kafka for the integration engine's adapters; replies, receipts and joins come back as internal messages.
serves: specs/process/scheduling/send-appointment-reminders.md specs/process/scheduling/receive-reminder-replies.md specs/process/scheduling/offer-freed-slot-to-waitlist.md specs/flow/scheduling/join-telemedicine-visit.md specs/process/scheduling/retry-telemedicine-room.md
depends-on: decisions/integration/structure/separate-integration-service.md decisions/hospital-backend/structure/modulith-events-and-kafka.md
---
## Context

Scheduling sends SMS, WhatsApp and email through @actor:messaging-gateway and creates rooms on @actor:telemedicine-platform; both answer back.

## Decision

- Only integration-engine adapters talk to @actor:messaging-gateway and @actor:telemedicine-platform.
- Scheduling publishes reminder-due and offer events to Kafka; the integration engine sends them.
- Delivery receipts, replies and participant joins come back to scheduling as internal messages, in scheduling's vocabulary.

## Alternatives

- **Scheduling calls the providers directly.** Rejected for the same reason as for the national registry: partner vocabulary and failures stay out of the clinical app.

## Consequences

- A gateway outage delays reminders but never blocks booking.
- Verification: import rules so no provider client is used outside the integration adapters, plus review.
