# MediCore — a hospital platform defined through a real session

MediCore is a hospital management platform for a private network of four general hospitals and about
twenty outpatient clinics, described by 524 openrecord records (109 decisions; 415 specs: 196 flows, 63
processes, 69 rules, 39 lifecycles, 48 quality targets) and no code.

Unlike `shop`, whose bodies were written from an outline, MediCore's store was produced the way a user
would produce one: a Claude Code session running as the lab user `orlab`, with openrecord
`v0.7.1-174-g524e504-local` and its skills deployed in a fresh project, ran the `openrecord-onboard` skill
while a person playing the tech lead answered its questions and confirmed each batch. The session was
told only about the product, never that its output would become a fixture. Every record was written by
the session through `record write`; this fixture is that store imported with
`scripts/fixture.py import`, and `scripts/fixture.py build medicore` rebuilds it byte for byte.

Covered domains: patient registry, scheduling, emergency, inpatient, the health record, orders (lab and
imaging), pharmacy, medication administration, surgery, billing, incidents, staff and supplies, with
their engineering decisions and quality targets, plus system-wide core, platform and integration
decisions. Not yet covered: the portal, integration in depth, access control, consent, reporting and
core delivery.

`queries/` holds questions for 60 of its records, sampled by component with the same mix of record types
as `shop` (30 decisions, 12 flows, 8 processes, 4 quality, 3 rule and 3 lifecycle specs), written blind
in the two steps `fixtures/README.md` describes. `benchmarks/` keeps the runs measured with them.

`tasks/` holds 12 labelled code changes (`fixtures/README.md#tasks`): which records govern each, for
measuring what `impact --files` and `search` hand an agent designing it.
