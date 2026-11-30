# Using the concerns catalogue

The concerns catalogue ships inside the `openrecord` binary. It is a guide to **what a project usually
has to decide**: ten concerns, and under each the topics where a decision is often worth recording. It
exists so you know what to ask, never what to write.

## Two levels, two jobs

- **A concern is the folder vocabulary.** A decision is filed under
  `decisions/<component>/<concern>/`. Pick the concern from the catalogue; a project that needs one the
  catalogue lacks simply invents it.
- **A topic names nothing.** Topics are a discovery checklist: facing an empty component, walk them as
  questions (*did anyone decide how rate limiting is applied? how secrets are rotated?*). Never create a
  folder named after a topic; a subgroup is named for whatever its cluster of records shares.

## Before filing a decision

Read the concern's `boundaries`. Each says what belongs to a neighbouring concern instead, or to a spec
rather than a decision (a measurable target goes to a `quality` spec, behaviour an actor sees goes to a
functional spec).

## Query it, one level at a time

```
openrecord concerns                    # every concern: id and description
openrecord concerns security           # one concern: its boundaries and topics
openrecord concerns security/rate-limiting
```

Each prints JSON. Go down only as far as the step needs; never ask for more than you will read.

A concern's topic is also its verification key: `security/rate-limiting` in this catalogue is
`openrecord verification security/rate-limiting` in the verification catalogue.
