title: Large card payments are screened before capture
description: A card payment above 500 in any currency is sent to the fraud screening service before it is captured.
---
## Context

Large card payments carry most of the fraud loss.

## Decision

A card payment above 500 is screened before capture, and a rejected one is never captured.

## Alternatives

Screening every payment was dropped: it slowed small payments for little gain.

## Consequences

Capture waits for the screening result on large card payments.
