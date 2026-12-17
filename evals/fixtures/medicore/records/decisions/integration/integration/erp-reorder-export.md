title: Reorder suggestions sent to the ERP as nightly CSV over SFTP
description: The integration engine sends each night at 01:00 a CSV of reorder suggestions per pharmacy site to the ERP over SFTP.
serves: specs/process/pharmacy/export-reorder-suggestions.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

Purchase orders are made in the network's @actor:erp, outside MediCore.

## Decision

Every night at 01:00 the integration engine sends a CSV file of reorder suggestions per pharmacy site to the @actor:erp over SFTP.

## Alternatives

None recorded.

## Consequences

- The CSV layout is a contract with the ERP team.
- Verification: a test of the generated CSV against the agreed layout.
