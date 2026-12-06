title: Inbound HL7 deduplicated by message control ID
description: The integration engine deduplicates inbound HL7 by message control ID, kept 30 days, before anything reaches the modules.
serves: specs/process/orders/receive-analyzer-results.md specs/process/orders/receive-study-available.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

HL7 senders retry when an ACK is lost; the same message can arrive several times.

## Decision

The integration engine records each inbound message control ID per sender for 30 days and drops repeats before forwarding anything to the modules; it still ACKs the repeat.

## Alternatives

None recorded.

## Consequences

- A repeat older than 30 days is not caught here; module-level idempotency still applies.
- Verification: a test delivering the same message twice.
