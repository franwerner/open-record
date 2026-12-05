---
title: Store credit is a ledger
description: Store credit is an append-only ledger of grants and spends per customer, and the balance is its sum.
status: accepted
serves: [specs/flow/issue-store-credit.md]
body-hash: ee9218e1cb4132bd96f35dc592cee10c2276c8ae8ec0379b401e342cbae6bd74
---

## Context

@actor:support-agent grants store credit as goodwill, or instead of a card refund when
@actor:customer prefers it, and credit is spent at checkout. The first version kept a `balance` column on
the account and changed it in place; when a refund and an order touched it at the same time, 30.00 EUR
of credit disappeared and nobody could say where, because nothing recorded how the balance got there.

## Decision

Store credit is an append-only ledger of entries per account and currency, and the balance is their sum.

- An entry has an account, a currency, a signed amount in minor units, a type, a reason, the staff
  member or order that caused it, and a time. Types: `grant` (positive), `spend` (negative), `reversal`
  (positive, returning a spend of a cancelled order) and `adjustment` (either sign, made only by @actor:merchant).
- Entries are never updated or deleted. A mistake is corrected with a new entry that points at the one
  it corrects.
- The balance per currency is the sum of entries; a projection is updated in the same transaction for
  fast reads and can be rebuilt from the ledger at any time.
- A spend is written in the order's placement transaction, under a per-account advisory lock, and is
  refused if it would make the balance negative.
- Credit is only spent on orders in its currency and only by an account; it cannot be withdrawn as cash
  and does not expire.
- Limits on grants are in `specs/flow/issue-store-credit.md`.

## Alternatives

- **A balance column changed in place.** Rejected: no history, and lost updates under concurrency.
- **Gift cards from @actor:payment-provider.** Rejected: a fee per card and a code to type, for credit
  tied to one account anyway.
- **Credit in the base currency, converted when spent.** Rejected: the amount would change with
  exchange rates.

## Consequences

- Every unit of credit can be traced to who granted it and where it was spent.
- The balance costs a sum or a projection read; the projection must stay consistent with the ledger.
- Credit never expires, so it stays on the books as a liability until spent.
