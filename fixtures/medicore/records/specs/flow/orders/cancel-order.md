title: Cancel an order
description: The ordering clinician cancels an order before collection or performance; the lab can cancel a collected order with a reason.
components: hospital-backend staff-web
initiated-by: physician resident-physician lab-technician
---
## Purpose

An order no longer needed must stop before it costs a specimen or a study.

## Main flow

1. The ordering @actor:physician or @actor:resident-physician cancels a placed order with a reason.
2. The order is cancelled; an imaging cancellation is sent to the RIS/PACS; `order-cancelled` is published.

## Branches

- **[1] the lab cancels**: a @actor:lab-technician cancels a collected order with a reason, and the ordering clinician is notified.

## Errors facing the actor

- Order already received by the lab or study already performed: "This order can no longer be cancelled". Nothing changes.

## Scenarios

### Scenario: cancelled before collection

- **GIVEN** a placed lab order
- **WHEN** the @actor:physician cancels it with a reason
- **THEN** it is cancelled and `order-cancelled` is published

### Scenario: imaging cancelled

- **GIVEN** a placed CT order
- **WHEN** the @actor:resident-physician cancels it
- **THEN** it is cancelled and the cancellation is sent to the RIS/PACS

### Scenario: too late

- **GIVEN** a received lab order
- **WHEN** the @actor:physician tries to cancel it
- **THEN** the message "This order can no longer be cancelled" is shown
