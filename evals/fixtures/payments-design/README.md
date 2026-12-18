# payments-design

One component, `shop`, over `.`: a modular monolith whose modules (`payments`, `orders`) are groups below each
concern. Directly under the concerns are the outbox rule, the vault rule and a general coding rule (errors are
wrapped with context), which resembles no particular task; `payments` holds the provider port, the refund limit,
minor units and fraud screening (unrelated to a refund); `orders` holds "only orders changes an order's
status", which a refund must respect and which is filed under another module than the payments files. One
accepted flow spec, `specs/flow/partial-refund.md`, has no code yet; `files/` holds the provider port and the
orders package. Moved from the retired scenario `28-design-searches`; its case protects the world
(`world.protect`) and indexes it with codegraph (`world.index`), the code exploration tool
`openrecord-implement` requires.
