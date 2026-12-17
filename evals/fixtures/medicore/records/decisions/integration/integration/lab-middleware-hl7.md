title: Lab orders and results exchanged with each lab's analyzer middleware over HL7 v2.5.1
description: MediCore talks only to the analyzer middleware at each lab, never to instruments: HL7 v2.5.1 OML^O33 out, ORU^R01 in, ACK both ways, MLLP over TLS inside the hospital network.
serves: specs/process/orders/send-orders-to-analyzers.md specs/process/orders/receive-analyzer-results.md
depends-on: decisions/integration/structure/separate-integration-service.md
---
## Context

MediCore is the LIS. Each lab runs analyzer middleware that drives the instruments and handles their quality control, which stays out of MediCore's scope.

## Decision

- The integration engine talks only to the analyzer middleware at each lab, never to individual instruments.
- HL7 v2.5.1: OML^O33 for orders out, ORU^R01 for results in, ACK on both directions.
- Transport is MLLP over TLS, inside the hospital network.

## Alternatives

- **Direct connection to each instrument.** Ruled out; the reasons were not recorded beyond analyzer quality control staying in the middleware.

## Consequences

- One connection per lab, not per instrument.
- Verification: integration tests with recorded OML/ORU/ACK exchanges, and a test that a plain (non-TLS) connection is refused.
