title: All patient data stays in Chile
description: All patient data, backups and logs stay in Chile; any SaaS that touches patient data must be hosted in Chile.
---
## Context

MediCore holds the clinical records of a Chilean hospital network and uses external services, such as the telemedicine platform, that touch patient data.

## Decision

- All patient data, including backups and logs, is stored and processed in Chile.
- Any SaaS that touches patient data must be hosted in Chile.

This rules out regions of the large US cloud providers that are not located in Chile.

## Alternatives

None recorded.

## Consequences

- Hosting, backup storage, log storage and every vendor touching patient data must be checked for location before adoption.
- The telemedicine platform was chosen as a Chilean-hosted service for this reason.
- Verification: manual review of infrastructure and vendors, at adoption and periodically.
