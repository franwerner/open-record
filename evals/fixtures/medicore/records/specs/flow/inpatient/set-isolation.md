title: Set or lift isolation
description: The infection-control nurse sets or lifts isolation; a physician or nurse can set a provisional isolation that the infection-control nurse must confirm or lift within 24 hours.
components: hospital-backend staff-web nurse-mobile
initiated-by: infection-control-nurse physician resident-physician nurse
---
## Purpose

Isolation protects other patients and staff. Ward staff (@actor:physician, @actor:resident-physician, @actor:nurse) can act at once with a provisional isolation; the @actor:infection-control-nurse decides.

## Main flow

1. The @actor:infection-control-nurse sets contact, droplet or airborne isolation on a patient, with the reason, or lifts an existing one.
2. The isolation shows on the bed board and at the bedside, and constrains bed assignment as bed-assignment-constraints requires.

## Branches

- **[1] a @actor:physician or @actor:nurse sets it**: the isolation is provisional. It applies immediately in full, and the @actor:infection-control-nurse must confirm or lift it within 24 hours.
- **[1] the @actor:infection-control-nurse confirms or lifts a provisional isolation**: it becomes confirmed, or ends.

## Edge cases

- A provisional isolation neither confirmed nor lifted 24 hours after it was set is flagged to the @actor:infection-control-nurse; it stays in force.

## Errors facing the actor

- No isolation type or no reason: "Required: <list of missing fields>". Nothing is set.
- Lifting by a @actor:physician or @actor:nurse: the action is not offered.

## Scenarios

### Scenario: provisional set by nurse

- **GIVEN** an admitted patient with suspected influenza
- **WHEN** a @actor:nurse sets droplet isolation with the reason
- **THEN** a provisional droplet isolation is in force and shown on the bed board

### Scenario: confirmed

- **GIVEN** a provisional isolation set 3 hours ago
- **WHEN** the @actor:infection-control-nurse confirms it
- **THEN** it is confirmed

### Scenario: not confirmed in time

- **GIVEN** a provisional isolation set 24 hours ago, neither confirmed nor lifted
- **WHEN** the time passes
- **THEN** it is flagged to the @actor:infection-control-nurse and stays in force

### Scenario: nurse cannot lift

- **GIVEN** a confirmed isolation
- **WHEN** a @actor:nurse looks for the lift action
- **THEN** none is offered
