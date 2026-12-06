title: Money as integer CLP, with UF amounts converted at the date of service
description: Amounts are stored as an integer plus unit (CLP or UF); UF amounts convert to CLP at the UF value of the date of service, loaded daily at 06:00 from the Banco Central.
serves: specs/rule/billing/tariff-selection.md specs/process/billing/load-daily-uf.md
---
## Context

Chilean pesos have no decimals. ISAPRE plan values and some private agreements are set in UF, an indexed unit whose CLP value changes daily.

## Decision

- Money is stored as an amount plus its unit: CLP as an integer number of pesos, or UF with its own precision.
- A UF amount is converted to CLP at the UF value of the date of service.
- The daily UF value is loaded at 06:00 from the Banco Central; if the load fails, the previous value is kept and an alert is raised.

## Alternatives

None recorded.

## Consequences

- Every charge stores both the original amount and unit and the converted CLP amount.
- Verification: property-based tests of conversion and rounding.
