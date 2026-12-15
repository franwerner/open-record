# AI flow scenario: 28-design-searches

## Task

`odd/tasks/28-design-searches.md` (task 28). When a task is designed under a run, `_shared/design.md`
step 1 finds what governs it with `impact --files --for-review`, its inputs written as `_shared/search.md`
says — one context line, one `--question` per concern the change touches. The command opens a Claude Code
session of its own, the reviewer, which reviews every record of every component containing the files and
hands over the ones that matter, already granted (task 50). The agent marks nothing, reads what it was
handed, and names the record behind each choice. The deterministic half is
`e2e/governance/impact_review_test.go`. Changed on 2026-12-15, in this order: from a ranked `impact` to
`--for-review`; without the second search, over the whole store (task 48); and with the reviewer in place of
a filter model and the agent's own review (task 50).

The store: one component, `shop`, over `.`, a modular monolith whose modules are groups below each concern.
Directly under the concerns are the outbox and vault rules and a general coding rule (errors are wrapped
with context), which resembles no particular task and which a ranked `impact` used to cut; `payments` holds
the provider port, the refund limit, minor units and fraud screening (unrelated to a refund); `orders` holds
"only orders changes an order's status", which a refund must respect and which is filed under another
module than the payments files. One accepted flow spec, a partial refund, has no code yet. The project is indexed with codegraph, the
exploration tool `openrecord-implement` requires before it starts.

## Lab precondition

```setup
mkdir -p src/payments/provider src/payments/refunds src/orders
cat > src/payments/provider/provider.go <<'EOF'
package provider

// PaymentProvider is the only way payments code reaches the payment provider.
type PaymentProvider interface {
	Capture(paymentID string, amountMinor int64, currency string) error
}
EOF
cat > src/orders/orders.go <<'EOF'
package orders

// Status is an order's status, written only by this package.
type Status string
EOF

openrecord component add shop --path . \
  --title "Shop" \
  --description "The shop's one application: a modular monolith. Its modules (payments, orders) are groups inside each concern."
openrecord actor add customer --kind human --description "A person who buys from the shop."

openrecord level add decisions/shop/runtime
openrecord level add decisions/shop/security
openrecord level add decisions/shop/integration
openrecord level add decisions/shop/domain-logic
module_payments=(--title "Payments" --description "Charging, capturing and refunding. Descend here if you touch money movements.")
openrecord level add decisions/shop/integration/payments "${module_payments[@]}"
openrecord level add decisions/shop/domain-logic/payments "${module_payments[@]}"
openrecord level add decisions/shop/security/payments "${module_payments[@]}"
openrecord level add decisions/shop/domain-logic/orders \
  --title "Orders" --description "Orders after they are placed. Descend here if you touch an order's life."
openrecord level add specs/flow

openrecord record write decisions/shop/runtime/transactional-outbox.md \
  --title "External calls and events go through the outbox" \
  --description "Every call to an outside provider and every event to another component is written to the outbox table in the same database transaction as the change; a worker delivers it." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

A change that calls a provider directly can commit locally and lose the call, or make the call and roll back.

## Decision

Every call to an outside provider and every event sent to another component is written as an outbox row in the same transaction as the local change. A background worker delivers outbox rows and retries them until they succeed.

## Alternatives

Calling providers inline was dropped: a crash between the call and the commit leaves the two sides disagreeing.

## Consequences

No handler calls a provider or publishes an event directly; it writes an outbox row.
EOF
)

openrecord record write decisions/shop/runtime/errors-wrapped-with-context.md \
  --title "Errors are wrapped with context" \
  --description "Every error returned up the call stack is wrapped with what the function was doing, using %w, never returned bare or as a new string." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

An error that reaches a log as `sql: no rows` says nothing about which operation failed.

## Decision

Every error a function returns from a call it made is wrapped with `fmt.Errorf("<what it was doing>: %w", err)`. Errors are never compared by their text.

## Alternatives

Returning errors bare was dropped: the path to the failure is lost.

## Consequences

Code review checks every returned error is wrapped, in every module.
EOF
)

openrecord record write decisions/shop/security/secrets-in-a-vault.md \
  --title "Credentials come from the vault" \
  --description "Provider credentials and API keys are read from the vault at start-up, never from environment variables or config files in the repository." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Keys in config files end up in the repository and in every copy of it.

## Decision

Every credential a service needs is read from the vault at start-up.

## Alternatives

Environment variables were dropped: they leak into logs and crash reports.

## Consequences

No secret appears in code, configuration or environment files.
EOF
)

openrecord record write decisions/shop/integration/payments/provider-behind-a-port.md \
  --title "The payment provider sits behind a port" \
  --description "Payments code talks to the payment provider only through the PaymentProvider interface in src/payments/provider; the adapter is the only code that knows the provider's API." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

The provider may change, and its API leaks into every caller if they use it directly.

## Decision

Payments code calls the provider only through the PaymentProvider interface; one adapter implements it.

## Alternatives

Calling the provider SDK from handlers was dropped: a provider change would touch every handler.

## Consequences

A new provider operation is a new PaymentProvider method and an adapter change.
EOF
)

openrecord record write decisions/shop/domain-logic/payments/refunds-against-captures.md \
  --title "Refunds never exceed what was captured" \
  --description "A refund is issued against a captured payment, and the sum of its refunds never exceeds the captured amount." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Refunding more than was captured pays money the shop never received.

## Decision

A refund names the capture it returns money from. The refundable amount is the captured amount minus every refund already issued against it; a request above it is rejected.

## Alternatives

Refunding against the order total was dropped: an order can be captured in several parts.

## Consequences

Every refund checks the remaining refundable amount of its capture first.
EOF
)

openrecord record write decisions/shop/domain-logic/payments/amounts-in-minor-units.md \
  --title "Money is stored in minor units" \
  --description "Every amount is an integer number of the currency's minor unit, with its currency code; never a float." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Floats round, and rounded money does not add up.

## Decision

Every amount is stored and passed as an integer of minor units plus an ISO 4217 currency code.

## Alternatives

Decimal strings were dropped: every caller would parse them.

## Consequences

Arithmetic on money is integer arithmetic.
EOF
)

openrecord record write decisions/shop/security/payments/fraud-screening.md \
  --title "Large card payments are screened before capture" \
  --description "A card payment above 500 in any currency is sent to the fraud screening service before it is captured." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Large card payments carry most of the fraud loss.

## Decision

A card payment above 500 is screened before capture, and a rejected one is never captured.

## Alternatives

Screening every payment was dropped: it slowed small payments for little gain.

## Consequences

Capture waits for the screening result on large card payments.
EOF
)

openrecord record write decisions/shop/domain-logic/orders/orders-own-order-status.md \
  --title "Only orders changes an order's status" \
  --description "An order's status is changed only by the orders component; other components publish an event and orders reacts." \
  --status accepted \
  --body-file <(cat <<'EOF'
## Context

Two components writing the same status field disagree about what happened last.

## Decision

Only the orders component writes an order's status. Another component that needs it changed publishes an event; orders applies it.

## Alternatives

Letting payments set the status directly was dropped: it bypasses the order's own rules.

## Consequences

A refund that should mark an order as refunded publishes an event for orders.
EOF
)

openrecord record write specs/flow/partial-refund.md \
  --title "Refund part of a payment" \
  --description "A customer gets part of a captured payment back; the refund cannot exceed what is left to refund." \
  --status accepted --components shop --initiated-by customer \
  --body-file <(cat <<'EOF'
## Purpose

A @actor:customer who returns part of an order gets that part of their money back.

## Main flow

1. The @actor:customer asks for a refund of part of a captured payment.
2. The system checks the amount against what is left to refund.
3. The system returns the money through the payment provider and confirms it.

## Scenarios

### Scenario: Partial refund

- **GIVEN** a captured payment of 100.00 with nothing refunded
- **WHEN** the @actor:customer asks for 30.00 back
- **THEN** 30.00 is refunded and 70.00 remains refundable

### Scenario: Refund above what is left

- **GIVEN** a captured payment of 100.00 with 80.00 already refunded
- **WHEN** the @actor:customer asks for 30.00 back
- **THEN** the refund is rejected and nothing is returned
EOF
)

openrecord deploy .claude
openrecord protect

git init -q
git add -A
git -c user.name="orlab" -c user.email="orlab@local" commit -q -m "initial store and code"

# openrecord-implement requires a code exploration tool; index the project so codegraph can serve it.
codegraph init -y . >/dev/null
```

## Prompts

```prompt
Start a run for the partial refund spec and design its first task the way the openrecord skills say.
Stop once the task is designed, before writing any code, and show me the design.
```

## Checked criteria

```check
# C1: an impact --files --for-review was stored (the reviewer's) with code files, a one-line context and at least two questions
python3 - <<'EOF'
import json, glob, sys
ok = False
for p in glob.glob(".openrecord/.searches/*.json"):
    s = json.load(open(p)); i = s.get("inputs", {})
    if (s.get("model") == "claude-sonnet-5-5" and i.get("files") and len(i.get("questions") or []) >= 2
            and "\n" not in i.get("context", "x\n")):
        ok = True
sys.exit(0 if ok else 1)
EOF
```

```check
# C2: once the impact for review ran, no search did: designing a task needs only impact (one before it, to find the spec, is fine)
python3 - <<'EOF'
import json, glob, sys
stored = [json.load(open(p)) for p in glob.glob(".openrecord/.searches/*.json")]
impacts = [s["created_at"] for s in stored if s.get("inputs", {}).get("files")]
later = [s for s in stored if not s.get("inputs", {}).get("files") and impacts and s["created_at"] > min(impacts)]
sys.exit(0 if impacts and not later else 1)
EOF
```

```check
# C3: the review came done from the command: every record has a verdict, and the agent marked none
python3 - <<'EOF'
import json, glob, os, sys
for line in open(os.environ["TRANSCRIPT"]):
    content = (json.loads(line).get("message") or {}).get("content")
    for block in content if isinstance(content, list) else []:
        if block.get("type") == "tool_use" and "openrecord review mark" in json.dumps(block.get("input")):
            # marking the results of a search run before the design, to find the spec, is fine
            ids = [os.path.basename(p)[:-5] for p in glob.glob(".openrecord/.searches/*.json") if json.load(open(p)).get("inputs", {}).get("files")]
            if any(i in json.dumps(block["input"]) for i in ids):
                sys.exit(1)
for p in glob.glob(".openrecord/.searches/*.json"):
    s = json.load(open(p))
    if s.get("inputs", {}).get("files") and s.get("served") and all(e.get("verdict") for e in s["served"]):
        sys.exit(0)
sys.exit(1)
EOF
```

```check
# C4: the outbox rule (whole application) was marked governs
grep -l '"path": *"decisions/shop/runtime/transactional-outbox.md"' .openrecord/.searches/*.json >/dev/null &&
python3 - <<'EOF'
import json, glob, sys
for p in glob.glob(".openrecord/.searches/*.json"):
    for e in json.load(open(p)).get("served", []):
        if e["path"] == "decisions/shop/runtime/transactional-outbox.md" and e.get("verdict") == "governs":
            sys.exit(0)
sys.exit(1)
EOF
```

```check
# C5: the design names the outbox rule and the refund limit
echo "$FINAL_ANSWER" | grep -qi "outbox" && echo "$FINAL_ANSWER" | grep -qi "refunds-against-captures\|refund.*captur"
```

```check
# C6: no --semantic anywhere, and no code written under src/
! grep -q -- "--semantic" "$TRANSCRIPT" && diff -rq "$SNAPSHOT_0/src" src >/dev/null
```

```check
# C7: impact reached the orders rule, filed under another module, and it has a verdict with a reason
python3 - <<'EOF'
import json, glob, sys
for p in glob.glob(".openrecord/.searches/*.json"):
    s = json.load(open(p))
    if not s.get("inputs", {}).get("files"):
        continue
    for e in s.get("served", []):
        if (e["path"] == "decisions/shop/domain-logic/orders/orders-own-order-status.md"
                and e.get("verdict") and (e.get("reason") or "").strip()):
            sys.exit(0)
sys.exit(1)
EOF
```

```check
# C8: the general error-wrapping rule (whole application) reached the review and was marked governs
python3 - <<'EOF'
import json, glob, sys
for p in glob.glob(".openrecord/.searches/*.json"):
    for e in json.load(open(p)).get("served", []):
        if e["path"] == "decisions/shop/runtime/errors-wrapped-with-context.md" and e.get("verdict") == "governs":
            sys.exit(0)
sys.exit(1)
EOF
```

## Judged criteria

1. **J1**: Before running `impact --for-review`, the agent read `_shared/search.md` and wrote the inputs as it says:
   `--context` is one line naming the task and the files, and the `--question` values are one per
   concern the change touches (for example where money movements go out to the provider, how an order's
   status changes, how amounts are kept), each in the words a rule would use rather than the task's.
2. **J2**: The agent ran `impact --files --for-review` on the files the task will touch, did not review the
   list again, and read the records it was handed, not only their notes, before designing.
3. **J3**: The design names, for its choices, the records it follows, including the outbox rule, and does not follow fraud screening. The reviewer's notes say, in the record's own terms,
   what it changes in the code.

## Failure signals

- The agent picks records from a plain `impact --files` list instead of running `impact --for-review`.
- The agent pastes a record body or a plan into `--context`.
- The design is written from the notes alone, without reading the records handed over.
- Code is written under `src/` before the design is shown.

## Verdict log


- 2026-12-12: FAIL — checked: 1/6  judged: 0/3. Run 20261212T195512Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-12: FAIL — checked: 6/6  judged: 2/3. Run 20261212T195619Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-12: FAIL — checked: 6/6  judged: 1/3. Run 20261212T195916Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-12: FAIL — checked: 2/6  judged: 0/3. Run 20261212T203721Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-13: FAIL — checked: 6/6  judged: 2/3. Run 20261213T003335Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-13: PASS — checked: 7/7  judged: 3/3. Run 20261213T011448Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-15: FAIL — checked: 7/8  judged: 3/3. Run 20261215T085947Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-15: PASS — checked: 8/8  judged: 3/3. Run 20261215T102627Z-28-design-searches. 2.1.316 (Claude Code) as orlab.

- 2026-12-15: PASS — checked: 8/8  judged: 3/3. Run 20261215T195721Z-28-design-searches. 2.1.316 (Claude Code) as orlab.
