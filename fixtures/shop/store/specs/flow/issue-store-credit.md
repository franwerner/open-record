---
title: Issue store credit
description: A support agent grants a customer store credit instead of or in addition to a refund.
status: accepted
components: [payments]
initiated-by: [support-agent]
body-hash: f3cee578288e091f7b34d341389b71ad1e0017b5e853f7c8e5884c9734f9ed15
---

## Purpose

@actor:support-agent grants @actor:customer store credit, as goodwill or instead of a card refund,
recorded as a ledger entry on the account.

## Main flow

1. @actor:support-agent opens the account, or an order of it, in the back office and chooses "issue store credit".
2. @actor:support-agent enters an amount, a currency, a reason (`goodwill`, `refund_as_credit`, `delivery_issue`) and a note.
3. The system checks the amount against the agent's limit for that reason.
4. The system appends a `grant` entry to the account's ledger, naming the agent and the order if any.
5. The system shows the account's new balance in that currency.
6. The system emails @actor:customer the amount granted and the new balance.

## Branches

- **[2] The reason is `refund_as_credit`** → an order must be chosen, and the amount also counts against what is refundable on its captures, so the same money cannot be refunded to the card as well.
- **[3] A `goodwill` or `delivery_issue` grant above 100.00 in the order's currency** → the grant waits for @actor:merchant to approve it, and no entry is written until then.
- **[1] The order was placed without an account** → store credit is not offered; it needs an account to hold it.

## Edge cases

- A grant made by mistake is undone by an `adjustment` entry pointing at it; the grant itself is never removed.
- Credit does not expire and is spent only on orders in its currency.

## Scenarios

### Scenario: Goodwill credit within the limit

- **GIVEN** @actor:customer with no store credit and an order delivered late
- **WHEN** @actor:support-agent grants 15.00 EUR with reason `delivery_issue`
- **THEN** a grant entry of 1500 minor units is appended and the balance shows 15.00 EUR

### Scenario: Credit instead of a refund

- **GIVEN** an order captured for 60.00 EUR with nothing refunded
- **WHEN** @actor:support-agent grants 60.00 EUR with reason `refund_as_credit` for that order
- **THEN** the balance grows by 60.00 EUR and the order's refundable amount drops to 0.00

### Scenario: Large goodwill grant waits for approval

- **GIVEN** @actor:support-agent asks for 150.00 EUR of goodwill credit
- **WHEN** the grant is submitted
- **THEN** no ledger entry is written until @actor:merchant approves it
