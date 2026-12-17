title: Swap a shift
description: A staff member proposes a swap, the other agrees, and the head nurse (nursing) or chief of service (physicians) approves if the credential and labour checks pass.
components: hospital-backend staff-web nurse-mobile
initiated-by: nurse physician resident-physician
---
## Purpose

Staff arrange swaps between themselves; the unit lead keeps them safe. Used by any rostered staff member, for example a @actor:nurse, @actor:physician or @actor:resident-physician.

## Main flow

1. The requester picks their shift and a colleague's shift to swap.
2. The colleague agrees.
3. The checks run for both people as if assigned: credentials and labour limits.
4. The head nurse (nursing swaps) or the chief of service (physician swaps) approves; the rota is amended and both are notified.

## Errors facing the actor

- A check fails: it is named. The swap cannot be approved.

## Scenarios

### Scenario: nursing swap

- **GIVEN** two 3B nurses who agree to swap nights
- **WHEN** the head nurse approves and the checks pass
- **THEN** the rota is amended

### Scenario: check fails

- **GIVEN** an agreed swap leaving one physician 10 hours of rest after a residency
- **WHEN** the chief of service tries to approve
- **THEN** it is refused naming the rest rule
