# Shopfront — a hypothetical project made only of records

Shopfront is a hypothetical online store platform described by about 200 openrecord records and no
code. It exists to measure openrecord on a store of realistic size — today, how well `search` finds the
records that govern a piece of work (`tools/embedbench`); later, how well code generated from these
records matches them.

| Path | What |
| --- | --- |
| `outline.py` | The project's skeleton: components, actors, and every record's path, title, description and relations. It wrote the stub sources once. |
| `src/<store path>` | One source per record: a header of `key: value` lines, a `---` line, then the body. |
| `build.py` | Writes every source through a freshly built binary in a temporary repository and copies the validated store to `store/`. `--check` only validates, giving a TODO body a valid placeholder. |
| `store/` | The generated store. Never edit it by hand: change `src/` and rebuild. |

```bash
MISE_GO_VERSION=1.26.11 python3 fixtures/shop/build.py --check   # while writing
MISE_GO_VERSION=1.26.11 python3 fixtures/shop/build.py           # replace store/
```

## The product

One merchant sells physical products to customers in several countries through a web storefront and a
public API. It is a modular monolith on one PostgreSQL database, with one component per part of the
business: `catalog`, `cart`, `checkout`, `payments`, `orders`, `inventory`, `accounts`,
`notifications`, and `platform` for cross-cutting technical choices. Components talk through public
interfaces and through domain events relayed by a transactional outbox.

Facts several records share — keep them identical everywhere:

- Amounts are integer minor units with an ISO 4217 currency code.
- Checkout reserves stock for 15 minutes; adding to a cart reserves nothing.
- A card is authorised when the order is placed and captured when it ships.
- Orders can be cancelled until picking starts; returns are accepted for 30 days after delivery.
- Carts live in Redis for 30 days. Deleted accounts wait 30 days, then are anonymised.
- Webhooks are signed with HMAC-SHA256 and retried with exponential backoff for 24 hours.
- Orders are kept seven years; notification logs 90 days; backups 30 days.

When two records touch the same subject, read the other one's title and description in `outline.py`
and agree with it. A record may name another by its store path in prose.

## Writing a body

Only the body is written; the header comes from the outline and stays as it is.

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
component would: the records are the only description of Shopfront there is.

## Known tensions

The writers, working one component each, settled most overlaps in the bodies. Two are left as they are,
since a real store carries tensions like these and they are useful for checking records against each
other:

- `decisions/accounts/security/verified-email-required.md` refuses orders from unverified accounts,
  while `specs/flow/checkout-as-guest.md` lets the same email order with no account at all.
- `decisions/platform/runtime/redis-for-caching.md` says losing Redis loses nothing that cannot be
  rebuilt or done without, and `decisions/cart/data/carts-in-redis.md` accepts losing carts as that
  exception.
