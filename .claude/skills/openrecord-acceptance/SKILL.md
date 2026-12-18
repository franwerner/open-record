---
name: openrecord-acceptance
description: "Trigger: task finished, acceptance test, end-to-end, lab, eval case, prove the feature works. Write and run the task's eval cases in the orlab lab before calling it done."
license: Apache-2.0
metadata:
  author: franwerner
  version: "4.0"
---

# Prove a task works, in the lab

A task is not done because the code compiles and its unit tests pass. It is done when a real,
locally-built `openrecord` behaves the way the task decided it would, both for the deterministic
things a Go test can assert exact values for, and for the parts only a real Claude Code session
exercises — what an actual agent, following the shipped skills, does when asked.

This repo splits that proof across two layers: deterministic Go tests under `e2e/<feature>/*_test.go`, and
eval cases under `evals/cases/<role>/<case>.yaml`, run by real agents as the persistent `orlab` lab user.
This skill writes the second layer and runs both. The case format, the checks and the lab are in
`evals/README.md`; read it before writing a case.

## Activation Contract

Trigger on: a task's acceptance is being defined (write the cases now, before implementing); a task
or feature is reported finished and needs proving before being called done; someone asks for an
acceptance test, an end-to-end check, an eval case, or "does this actually work"; a reference to "the lab,"
"orlab," or this skill by name. Do not trigger for ordinary unit/integration test runs
(`go test ./...`) alone — those are a precondition, not a substitute, and this skill does not
replace them.

## Hard Rules

- Cases are written when the task's acceptance is defined — before implementing — not
  reconstructed afterward. A deterministic check becomes a Go test in `e2e/<feature>/<name>_test.go`; what
  only an agent exercises becomes a case `evals/cases/<role>/<case>.yaml` (`evals/README.md#case-files`):
  a `world` (a fixture of `evals/fixtures/`, built with `harness/fixture.py`), steps (`say`, `talk`, `ask`,
  `change`), and under each step and at the end the checks it expects — `must` for what has to hold,
  `score` for partial credit; code checks wherever they can decide, a `judge` question only where they cannot.
  When no fixture fits, add one (`evals/fixtures/README.md`).
- A task is not accepted until **both** halves pass: `scripts/check.sh fast` and every eval case of the task.
  Either one failing means the task is not done yet.
- Assert **exact values** everywhere a check can — a code, an anchor, a JSON field's content, a file
  diff. Never settle for "exit code was zero" or "something came back."
- Never hand-edit the lab project's `.openrecord/` store. Every write goes through `openrecord`
  itself, run as `orlab`; a hand edit the case needs is a `change` step.
- Never drive a session by hand in a terminal — `scripts/check.sh eval <case>` runs every trial headlessly
  as `orlab`, with the transcript of every session saved. It installs openrecord from this checkout for
  `orlab` first (`evals/lab/refresh.sh`), so a stale binary is never measured; leave `--no-refresh` for
  re-runs of the same build.
- Judge strictly against the case's own checks — never a generic "did it seem reasonable." A judge verdict
  can itself be wrong: on a failure, read the transcript in `evals/.runs/<role>/<case>/<time>/trials.json`
  (the projects stay in `orlab`'s home, under `~orlab/evals/<run>/`) before concluding anything; report the
  evidence, don't just trust the verdict.
- If the lab is missing (`sudo -n -u orlab true` fails) or `orlab`'s Claude Code session is logged
  out (a trial fails with "OAuth session expired"), tell the person to run `sudo bash
  evals/lab/setup.sh` if the user doesn't exist yet, then do the one manual step nothing can script
  (`sudo -iu orlab claude` and `/login`), and **STOP**. Do not try to work around a missing lab.

## Decision Gates

- Defining acceptance for a task now, before implementing? Write the deterministic checks as
  `e2e/<feature>/<name>_test.go` and the agent ones as eval cases, check them with
  `scripts/check.sh eval lint <file>` (no session opened), then stop — there is nothing to run yet.
- Task reported finished? Does a case under `evals/cases/` already cover it? If so, read it
  alongside the task rather than writing a new one.
- Did `scripts/check.sh fast` pass? Run it first; do not open lab sessions against code that does not
  pass its own tests.

## Execution Steps

When a task's acceptance is defined (before implementing):
1. Write the deterministic checks as a new `e2e/<feature>/<name>_test.go` (the feature whose
   commands it drives, `docs/ARCHITECTURE.md#features`), using the shared harness (`e2e/README.md`,
   `e2e/harness/`, `e2e/fixture/`).
2. Write each agent case as `evals/cases/<role>/<case>.yaml` (`evals/README.md#case-files`): its
   `description`, `kind` (`regression` or `capability`), `world`, steps and checks. `scripts/check.sh eval lint`
   checks it.

When the task is reported finished:
1. Run `scripts/check.sh fast`.
2. Run `scripts/check.sh eval <case>` for each case of the task. It builds the harness, runs its tests and
   `eval lint`, refreshes openrecord for `orlab`, runs every trial, records the run in
   the results database `evals/.data/evals.db` and compares it with the run recorded before. `--no-record` tries
   a case without recording it; `--from <trials.json>` grades a saved run again without running it.
3. Read the report: each check's passes out of the trials, and "What did not pass". On any failure, read the
   saved transcript before concluding anything — a judge failure can itself be wrong; report evidence, not
   just the verdict.
4. Report pass/fail to the person, with the evidence that backs it. The task is accepted only when
   `scripts/check.sh fast` passed **and** every case of the task passed.

## Output Contract

Report: which case(s) ran, the run's raw results path, the fast-check result, the per-check report and the
final pass/fail — with evidence for any failure, read from the saved transcripts, not assumed from the
verdict alone.

## References

- `evals/README.md` — the case format, the steps and checks, the grader, the results database, the UI, the lab.
- `evals/lab/setup.sh`, `evals/lab/refresh.sh` — the lab itself.
- `scripts/check.sh` — the local-CI entry point (`fast`, `eval`).
- `evals/cases/<role>/<case>.yaml`, `evals/fixtures/<name>/` — the cases and the projects they start from.
- `evals/.runs/<role>/<case>/<time>/trials.json` — raw results, with every session's transcript.
- `evals/.data/evals.db` — every run, recorded or kept, compared with `scripts/check.sh eval compare <case>`
  and shown by `scripts/check.sh eval ui`.
- `e2e/README.md`, `e2e/harness/`, `e2e/fixture/` — the deterministic e2e harness and its fixture.
