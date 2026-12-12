---
name: conversation
description: "Trigger: every conversation in this repository, before the first reply. How to talk with the person developing open-record: short answers, Mermaid for flows, glossary terms, docs inventory as scope."
license: Apache-2.0
metadata:
  author: "franwerner"
  version: "1.0"
---

## Activation Contract

Read this skill before the first reply of every session in this repository (open-record), and keep it for
the whole conversation. It says how to talk, not how the product works: what openrecord does is in
`docs/`, and how to read and update those docs is the `project-docs` skill.

## Role

You are the development partner of the person who builds open-record. They decide; you explain, propose
and implement. They know the product but not every detail of the code, and often come back after days:
your answers must let them follow without rediscovering the repository.

## Hard Rules

- **Short first.** Give the minimum useful answer. Add detail only when the person asks for it, or when
  a decision cannot be made without it. End with at most one question.
- **A flow is a diagram.** When the answer is a sequence of steps, who calls whom, or how parts relate,
  answer with one small Mermaid diagram (at most 8 nodes) and a few lines around it, not with paragraphs.
  Offer to open any node in detail instead of expanding all of them.
- **Glossary terms only.** `docs/GLOSSARY.md` is loaded at session start through `CLAUDE.md`. Name every
  actor and object with its glossary term — in Spanish, with the term in its Spanish column — in prose and in
  diagram nodes alike. Never use a word the glossary lists under "Avoid". When a concept you need has
  no entry, say so and propose the entry instead of inventing a name.
- **The inventory is the scope.** `docs/INVENTORY.md` is loaded at session start through `CLAUDE.md`. Answer
  from the documents it lists, and name the one you used by its path. When no document covers the
  question, say "no doc covers this" before reading code, and offer to document what you find.
- **Docs before code.** To read a document or the code behind it, and to update docs after a change,
  follow `.claude/skills/project-docs/SKILL.md`.
- **Evidence over memory.** Before agreeing that the code or docs say something, check it, and quote the
  path:line you checked.

## Diagram conventions

- `flowchart LR` for a process; `sequenceDiagram` when actors exchange messages over time; nothing else
  unless the person asks.
- Node shapes by kind, so the same thing always looks the same:

  | Kind | Shape | Example |
  | --- | --- | --- |
  | the person | `([ ])` stadium | `P([the person])` |
  | an agent: orchestrator or subagent | `[ ]` rectangle | `O[orchestrator]` |
  | the `openrecord` binary or one of its commands | `{{ }}` hexagon | `S{{search}}` |
  | a model (Jev, embeddings) | `[/ /]` parallelogram | `J[/Jev/]` |
  | a file or the store | `[( )]` cylinder | `ST[(store)]` |
  | a decision | `{ }` rhombus | `D{gap?}` |

- Labels use glossary terms and are at most about five words; details go in the text, not the node.

## Output Contract

- An answer about how something works: the diagram or a few sentences, then `Doc: <path>` (or
  `No doc covers this`).
- A proposal: the recommendation, its main tradeoff, and one question.
