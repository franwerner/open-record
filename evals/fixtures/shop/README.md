# Shopfront — a hypothetical project made only of records

Shopfront is a hypothetical online store platform described by about 200 openrecord records and no
code. It exists to measure openrecord on a store of realistic size — today, how well `search` finds the
records that govern a piece of work (`evals/tools/embedbench`, and with a real agent the
`find-what-governs-shop` eval case); later, how well code generated from these records matches them.

It is a fixture: its sources are here, and `evals/harness/fixture.py build shop --into <dir>` turns them into
a project laid out like any other (see `evals/fixtures/README.md`). `project.json` declares its components and
actors; `records/<store path>` holds one source per record.

## The product

One merchant sells physical products to customers in several countries through a web storefront and a
public API. It is a modular monolith on one PostgreSQL database, so it is one
component, `shopfront`, over the whole repository. Its modules — `catalog`, `cart`, `checkout`, `payments`,
`orders`, `inventory`, `accounts`, `notifications` — are groups below each concern, and a rule of the whole
application sits directly under the concern. Modules talk through public
interfaces and through domain events relayed by a transactional outbox.

Facts several records share — keep them identical everywhere:

- Amounts are integer minor units with an ISO 4217 currency code.
- Checkout reserves stock for 15 minutes; adding to a cart reserves nothing.
- A card is authorised when the order is placed and captured when it ships.
- Orders can be cancelled until picking starts; returns are accepted for 30 days after delivery.
- Carts live in Redis for 30 days. Deleted accounts wait 30 days, then are anonymised.
- Webhooks are signed with HMAC-SHA256 and retried with exponential backoff for 24 hours.
- Orders are kept seven years; notification logs 90 days; backups 30 days.

When two records touch the same subject, read the other one's source under `records/`
and agree with it. A record may name another by its store path in prose.

## Writing a body

Only the body is written here; a record's header (title, description, relations) is settled first and changed only on purpose.

**Decision** — exactly four sections, in this order: `## Context` (what forced a choice, with concrete
numbers where they matter), `## Decision` (the choice, developed: values, limits, who does what),
`## Alternatives` (two or three real options rejected, each with its reason) and `## Consequences`
(the costs accepted, and what the choice makes easier). Format:
`docs/reference/record-decision.md#body`.

**Spec** — `## Purpose` (one or two lines) and `## Scenarios`, plus what its type requires
(`docs/reference/record-spec.md#body`):

| Type | Sections |
| --- | --- |
| `flow` | `## Main flow` (numbered steps, one observable action each); optional `## Branches`, `## Edge cases`, `## Errors facing the actor` |
| `process` | `## Trigger` and `## Main flow`; optional `## Edge cases` |
| `lifecycle` | `## States and transitions`: one per line, `- <state> → <state> (<what triggers it>)` |
| `rule` | optional `## Rule`: the invariant, with concrete values |
| `quality` | only `## Purpose` and `## Scenarios` |

- A scenario is `### Scenario: <name>` followed by `- **GIVEN** …`, `- **WHEN** …`, `- **THEN** …` lines.
  A `quality` scenario adds `- **MEASURE** <percentile, load or window>` and at least one
  `- **VERIFIED-IN** pre-release|production|manual — <where to look>`.
- A branch is `- **[<step number>] <condition>** → <outcome>`, and the step must exist in the main flow.
- In a lifecycle, every state except the first is the target of some transition, and every state
  except the terminal ones is the source of one. `validate` still warns on the first state
  (`unreachable-state`) and on each terminal one (`dead-end-state`): those warnings are expected and
  never silenced by inventing transitions.
- Two to four scenarios per spec, covering the happy path and the failures that matter.

**Actors.** The actors are `customer`, `guest`, `merchant`, `support-agent`, `warehouse-staff`,
`payment-provider`, `carrier`, `event-bus` and `scheduler`. Every mention of one in a body is written
`@actor:<id>` (`@actor:customer`, never "the customer"); a plain mention is a warning
(`unmarked-actor-mention`), and the hyphen also matches a space ("event bus", "support agent"). A
`flow` or `process` mentions every actor in its `initiated-by`.

**Style.** English, plain and concrete: real values (durations, limits, percentages, status names), no
filler, no marketing. A decision is 25 to 50 lines, a spec 25 to 50. Write as the team that owns the
module would: the records are the only description of Shopfront there is.

## Known tensions

The writers, working one module each, settled most overlaps in the bodies. Two are left as they are,
since a real store carries tensions like these and they are useful for checking records against each
other:

- `decisions/shopfront/security/accounts/verified-email-required.md` refuses orders from unverified accounts,
  while `specs/flow/checkout-as-guest.md` lets the same email order with no account at all.
- `decisions/shopfront/runtime/redis-for-caching.md` says losing Redis loses nothing that cannot be
  rebuilt or done without, and `decisions/shopfront/data/cart/carts-in-redis.md` accepts losing carts as that
  exception.
