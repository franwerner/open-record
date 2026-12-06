title: Receive an ED admission request
description: An admission request from the ED becomes a pending request on the bed board; if the ED visit closes otherwise, the request is cancelled.
components: inpatient emergency
initiated-by: clock
---
## Purpose

ED admission requests enter the same bed queue as every other bed need. Recorded as initiated by @actor:clock; the actual trigger is the internal events below.

## Trigger

`admission-requested` published by emergency (request-inpatient-admission); `ed-visit-closed` with an outcome other than admitted.

## Main flow

1. On `admission-requested`, a pending ED admission request is created with specialty, bed type, priority and provisional diagnosis.
2. On `ed-visit-closed` with an outcome other than admitted, the matching request is cancelled and any assigned bed becomes available.

## Edge cases

- The same event delivered twice creates one request.

## Scenarios

### Scenario: request created

- **GIVEN** an ED physician requests admission
- **WHEN** `admission-requested` is published
- **THEN** a pending ED request appears on the bed board

### Scenario: cancelled on transfer

- **GIVEN** a bed-assigned ED request
- **WHEN** the ED visit closes as transferred
- **THEN** the request is cancelled and the bed is available

### Scenario: duplicate event

- **GIVEN** a request already created
- **WHEN** the same event is delivered again
- **THEN** no second request is created
