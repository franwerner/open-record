---
title: Refund status
description: The states of a refund from requested to succeeded or failed.
status: accepted
components: [payments]
body-hash: 2245d120295c7b48a181db6855a5000e966094ded093edb8bcb1d8fcd12ef962
---

## Purpose

The states one refund goes through, from the request by a person in the back office to the provider's
confirmation, failure, or a refusal of approval.

## States and transitions

- requested → submitted (the amount is within what the capture has left and the requester's limit)
- requested → pending_approval (the amount is above the requester's limit)
- pending_approval → submitted (@actor:merchant approves it)
- pending_approval → rejected (@actor:merchant rejects it, or nobody approves it within 7 days)
- submitted → succeeded (the provider confirms the refund by webhook)
- submitted → failed (the provider reports the refund failed)

## Scenarios

### Scenario: Refund within the limit

- **GIVEN** a refund of 40.00 EUR requested by @actor:support-agent, within their limit
- **WHEN** it is created
- **THEN** it goes straight to `submitted` and is sent to @actor:payment-provider

### Scenario: Refund above the limit

- **GIVEN** a refund of 650.00 EUR requested by @actor:support-agent
- **WHEN** it is created
- **THEN** it waits in `pending_approval` and nothing is sent to the provider until @actor:merchant approves it

### Scenario: Failed refund frees the amount

- **GIVEN** a refund of 25.00 EUR in `submitted`
- **WHEN** the provider reports it failed
- **THEN** it is `failed` and the 25.00 EUR is refundable again on its capture
