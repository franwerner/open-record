title: Receive national registry notifications
description: Deaths, death retractions and name changes pushed by the national registry are applied to the matching record exactly once.
components: patient-registry integration
initiated-by: national-health-id
---
## Purpose

The national registry is the authority on deaths and legal names. @actor:national-health-id pushes those changes and the registry applies them.

## Trigger

A notification pushed by @actor:national-health-id: a death, a death retraction or a name change.

## Main flow

1. The notification is matched to a record by national ID; a merged record resolves to its survivor.
2. A death: the record becomes deceased and `patient-deceased` is published.
3. A name change: the name is updated, history records "national registry" as source and `demographics-updated` is published.
4. A death retraction: the record stays deceased and an item goes to the @actor:him-officer queue to reverse it.

## Edge cases

- A national ID no record carries: the notification is ignored and logged.
- The same notification delivered twice: the second is ignored.

## Scenarios

### Scenario: death pushed

- **GIVEN** an active record with national ID N
- **WHEN** a death for N is pushed
- **THEN** the record is deceased and `patient-deceased` is published

### Scenario: death on merged record

- **GIVEN** record X with national ID N merged into Y
- **WHEN** a death for N is pushed
- **THEN** Y is deceased

### Scenario: name change pushed

- **GIVEN** an active record with national ID N
- **WHEN** a name change for N is pushed
- **THEN** the name is updated, history shows "national registry" as source and `demographics-updated` is published

### Scenario: death retracted

- **GIVEN** a record made deceased by a registry death
- **WHEN** the registry pushes a retraction
- **THEN** the record stays deceased and an item is queued for the @actor:him-officer

### Scenario: unknown national ID

- **GIVEN** no record with national ID N
- **WHEN** a notification for N is pushed
- **THEN** nothing changes and the notification is logged

### Scenario: duplicate notification

- **GIVEN** a death notification already applied
- **WHEN** the same notification is delivered again
- **THEN** nothing changes and no second event is published
