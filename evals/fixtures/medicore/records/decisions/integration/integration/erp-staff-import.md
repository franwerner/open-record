title: Staff imported from the ERP as a nightly SFTP file
description: The ERP sends a staff file over SFTP at 02:30 with hires, contract changes, terminations and electronic sick leave; urgent terminations are done directly in MediCore.
serves: specs/process/staff/sync-staff-from-erp.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

HR master data lives in the @actor:erp.

## Decision

- Every night at 02:30 the @actor:erp file arrives over SFTP and the integration engine hands it to staff.
- People are matched by RUT (through its blind index) to MediCore's internal id.
- Urgent terminations are done by the system administrator in MediCore and matched when the file arrives.

## Alternatives

None recorded.

## Consequences

- A same-day hire cannot work in MediCore until the next night's file.
