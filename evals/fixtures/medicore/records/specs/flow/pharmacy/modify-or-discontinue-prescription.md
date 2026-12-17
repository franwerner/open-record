title: Modify, hold, renew or discontinue a prescription
description: The prescriber changes, holds, resumes, renews or stops an order; a change returns it to verification.
components: hospital-backend staff-web
initiated-by: physician resident-physician
---
## Purpose

Treatment changes every day; each change is a new version the pharmacist checks. Done by the @actor:physician or @actor:resident-physician.

## Main flow

1. The prescriber opens an active or on-hold order and changes dose, route or frequency; or holds, resumes, renews or discontinues it, with a reason for holds and discontinuations.
2. A changed or renewed order is a new version, checked again and pending verification; a hold, resume or discontinuation takes effect at once.

## Errors facing the actor

- Discontinue or hold without reason: "Give a reason". Nothing changes.

## Scenarios

### Scenario: dose changed

- **GIVEN** an active order
- **WHEN** the @actor:physician changes the dose
- **THEN** a new version is pending verification and the previous version stays in history

### Scenario: antibiotic renewed

- **GIVEN** an antibiotic flagged on day 6
- **WHEN** the @actor:resident-physician renews it for 5 more days
- **THEN** the renewal is pending verification and the 7-day auto-stop no longer applies to it

### Scenario: discontinued

- **GIVEN** an active order
- **WHEN** the @actor:physician discontinues it with a reason
- **THEN** it is discontinued at once
