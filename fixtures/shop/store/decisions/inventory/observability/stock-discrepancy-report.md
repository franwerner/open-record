---
title: Stock discrepancies are reported
description: Differences between counted and recorded stock above 2% are reported to the merchant weekly.
status: accepted
serves: [specs/flow/adjust-stock-count.md]
body-hash: 71ee5453b5b1a5c52b4cb693a43842b4aa069da30c02d686deb011a950d9e287
---

## Context

Physical counts rarely match the recorded on-hand count exactly: scanning errors, unrecorded damage,
mispicks and theft each move a few units. Small differences are noise; large or repeated ones point to
a process problem, such as a receiving step skipped or a shelf mislabelled. Adjustments
(specs/flow/adjust-stock-count.md) correct the count but, on their own, nobody looks at them again.

## Decision

Every week @actor:merchant receives a report of the stock count adjustments whose difference is above
2% of the recorded count.

- Each adjustment movement (decisions/inventory/data/stock-movements-ledger.md) stores the count before
  and after. The discrepancy is `|counted − recorded| ÷ recorded`; when the recorded count was 0, any
  counted unit is a discrepancy.
- Every Monday at 06:00 store time @actor:scheduler builds the report for the previous Monday to Sunday.
  It lists each variant and warehouse above 2%, with recorded and counted units, the difference in units
  and at cost price, the person who counted, and the note.
- The report ends with totals per warehouse and the ten variants with the largest difference at cost.
- A variant above 2% in three consecutive weeks is marked "recurring".
- The report is emailed to @actor:merchant and to each warehouse's manager, and stays available in the
  back office for 12 months. When no adjustment exceeds 2%, a one-line email says so.

## Alternatives

- **Report every adjustment.** Rejected: most are one or two units, and a long list hides the ones that
  matter.
- **An immediate alert per discrepancy.** Rejected: discrepancies are reviewed with the warehouse
  weekly, not acted on within hours.
- **A fixed threshold in units.** Rejected: 5 units is noise for a variant with 2,000 on hand and
  everything for one with 6.

## Consequences

- Differences below 2% are never reviewed, however often they repeat on a large count.
- Recorded counts at cost need a cost price per variant, which @actor:merchant must keep.
