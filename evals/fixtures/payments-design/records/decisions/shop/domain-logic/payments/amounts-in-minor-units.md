title: Money is stored in minor units
description: Every amount is an integer number of the currency's minor unit, with its currency code; never a float.
---
## Context

Floats round, and rounded money does not add up.

## Decision

Every amount is stored and passed as an integer of minor units plus an ISO 4217 currency code.

## Alternatives

Decimal strings were dropped: every caller would parse them.

## Consequences

Arithmetic on money is integer arithmetic.
