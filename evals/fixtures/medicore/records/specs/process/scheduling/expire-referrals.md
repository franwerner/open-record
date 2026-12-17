title: Expire referrals
description: Open referrals expire 180 days after creation.
components: hospital-backend
initiated-by: clock
---
## Purpose

A referral is a clinical judgement made at a point in time; after 180 days unused it no longer stands. Triggered by @actor:clock.

## Trigger

Daily at midnight.

## Main flow

1. Every open referral created 180 days ago or more becomes expired.

## Edge cases

- Scheduled, attended and cancelled referrals are not affected.
- Running twice on the same day changes nothing the second time.

## Scenarios

### Scenario: referral expires

- **GIVEN** an open referral created 180 days ago
- **WHEN** the job runs
- **THEN** the referral is expired

### Scenario: young referral kept

- **GIVEN** an open referral created 179 days ago
- **WHEN** the job runs
- **THEN** it stays open

### Scenario: scheduled referral not expired

- **GIVEN** a scheduled referral created 200 days ago
- **WHEN** the job runs
- **THEN** it stays scheduled
