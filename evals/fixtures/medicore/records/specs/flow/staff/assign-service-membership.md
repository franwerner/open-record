title: Assign service membership
description: The credentialing officer assigns a staff member to the services, wards or units and sites they work in.
components: hospital-backend staff-web
initiated-by: credentialing-officer
---
## Purpose

Rotas, worklists and access follow service membership. Maintained by the @actor:credentialing-officer.

## Main flow

1. The @actor:credentialing-officer adds or ends a membership: service or unit, site, start date, end date if known.
2. The staff member can be rostered there from the start date.

## Scenarios

### Scenario: added

- **GIVEN** a nurse joining ward 4A on the 1st
- **WHEN** the membership is added from the 1st
- **THEN** they can be rostered on 4A from the 1st

### Scenario: ended

- **GIVEN** a membership ending on the 30th
- **WHEN** a shift on the 2nd of next month is assigned
- **THEN** it is refused
