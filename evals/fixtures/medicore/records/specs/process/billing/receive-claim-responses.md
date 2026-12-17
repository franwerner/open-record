title: Receive claim responses
description: Electronic responses from FONASA and the four largest ISAPREs update claims to accepted, partly accepted or rejected with reasons.
components: hospital-backend integration
initiated-by: insurer
---
## Purpose

Electronic insurers answer electronically; their responses update claims without retyping.

## Trigger

A claim response from an @actor:insurer connected electronically.

## Main flow

1. The response is matched to its claim.
2. The claim becomes accepted, partly accepted or rejected, with the @actor:insurer reasons per line.
3. Rejected and partly accepted claims appear in the @actor:billing-clerk rejection list.

## Edge cases

- The same response twice is applied once.
- A response for an unknown claim is held for the @actor:billing-clerk.

## Scenarios

### Scenario: rejected

- **GIVEN** a submitted Banmédica claim
- **WHEN** Banmédica rejects two lines
- **THEN** the claim is partly accepted and the two lines show their reasons

### Scenario: duplicate

- **GIVEN** a response already applied
- **WHEN** it arrives again
- **THEN** nothing changes
