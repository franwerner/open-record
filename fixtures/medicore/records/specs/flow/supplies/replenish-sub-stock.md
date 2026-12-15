title: Replenish a sub-stock
description: The warehouse clerk picks and delivers requested top-ups (daily 10:00 list, urgent requests, empty OR bins), first-expire-first-out.
components: hospital-backend staff-web
initiated-by: warehouse-clerk
---
## Purpose

Wards and ORs never run out. Done by the @actor:warehouse-clerk.

## Main flow

1. The @actor:warehouse-clerk opens the requested replenishments: the 10:00 below-par list, urgent requests and empty-bin requests, urgent first.
2. They pick each line, scanning items; lots are suggested first-expire-first-out.
3. On delivery at the sub-stock, stock moves from the central warehouse; non-chargeable items are issued to the ward.

## Errors facing the actor

- Not enough central stock: "Only <n> available". The line is delivered short and flagged.

## Scenarios

### Scenario: daily top-up

- **GIVEN** the 10:00 list for 3B
- **WHEN** it is picked and delivered
- **THEN** 3B is at par

### Scenario: short

- **GIVEN** 30 requested and 10 in the central warehouse
- **WHEN** it is picked
- **THEN** 10 are delivered and the shortfall is flagged
