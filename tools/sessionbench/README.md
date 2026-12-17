# sessionbench

Measures `search` end to end: a real Claude Code session, in a project built from a fixture with
openrecord's skills deployed, gets one fixture query's prompt followed by a fixed request to name the
records that govern the work. Nothing is handed to it: the agent decides whether and how to run
`openrecord search`, what to read and what to answer. Its answer's record paths are graded against the
query file's `target` and `also` (`evals/fixtures/README.md#queries`).

Where `tools/reviewbench` asks whether what `search` serves is enough for a fixed reviewer, this asks
whether the product works as an agent uses it, and records how the agent phrased its searches.

## Preparing the project

Sessions run as the lab user `orlab` (never as the developer, `CLAUDE.md`), logged in to Claude Code,
with `OPENROUTER_API_KEY` in `~orlab/creds.env`:

```sh
evals/lab/refresh.sh                                  # orlab's openrecord = this checkout
T=$(mktemp -d) && chmod 755 "$T"
evals/harness/fixture.py build medicore --into "$T/medicore" && chmod -R a+rX "$T"
sudo -n -u orlab bash -c "rm -rf ~/bench/medicore; mkdir -p ~/bench; cp -r $T/medicore ~/bench/medicore"
sudo -n -iu orlab bash -lc 'cd ~/bench/medicore && openrecord deploy .claude'
rm -rf "$T"
```

The queries stay in this repository: the session never sees them.

## Running

```sh
go run ./tools/sessionbench -project /home/orlab/bench/medicore -queries evals/fixtures/medicore/queries -limit 1
go run ./tools/sessionbench -project /home/orlab/bench/medicore -queries evals/fixtures/medicore/queries \
  -targets 10 -record evals/fixtures/medicore/benchmarks/search
```

- `-framing task|question`: what follows each prompt. `task` (default) asks which records govern the
  work before changing it, which is `openrecord-consult`'s case; `question` asks to answer it from the
  records, which is `openrecord-ask`'s.
- `-targets N` samples N targets evenly over the sorted query files, each with its three prompts.
- `-runner` is the program that runs one session (default `orlab-claude.sh`: `claude -p` as `orlab`,
  stream-json, Bash/Read/Glob/Grep allowed, no edits).
- `-concurrency` sessions at once (default 3); `-raw FILE` keeps every session's data; `-record DIR`
  writes the run's JSON and its row in `DIR/README.md`, like the other bench tools.

## What it measures

Per session, from the stream-json: whether the answer named the target and at which rank, turns, time
and cost, and every tool call the agent made. A subagent's calls appear in the stream with the id of
the Agent call that started them (`parent_tool_use_id`), so they are counted under the subagent's type
(`openrecord-explorer: Bash`) instead of the main agent's.

- **openrecord commands**: each `openrecord <subcommand>` in a shell call, main agent and subagents
  together, with or without the global `--repo` flag before it. A command whose first argument is a
  subcommand counts with it: `run status`, `run task` (for `run task done`), `review mark`. `Searches`
  keeps the full `search` commands.
- **Store accesses**: calls that touched `.openrecord/` without an openrecord command: Read, Grep or
  Glob with a path or pattern there, or a shell command naming it (`cat`, `ls`, `find`…). Each is kept
  as typed, prefixed by the subagent's type when one made it.
- **Skills**: the skills the session loaded with the Skill tool.
- **Denied calls**: the final result's `permission_denials`.
- **Tasks done**: each `openrecord run task done` in a shell call whose result was not an error. A call
  that ran several and failed counts none of them.
- **Use by model**: from the final result's `modelUsage`, which covers the main agent and its subagents,
  each model's tokens and cost; and its calls, the distinct model responses in the stream. The result's
  top-level `usage`, kept as the session's input and output tokens, counts the main agent only.

The report adds a *Tool use* table per level (commands and store accesses per session, sessions with a
store access, subagent calls per session, denied calls, sessions that loaded each skill), a *Cost by
model* table (calls, input tokens, context re-read per call — the cache reads divided by the calls —,
output tokens, cost, tasks done and cost per task done, per model and for all of them) and a store
accesses column per session. A model's cost per task done is its share of the cost divided by every task
the sessions finished; it is `-` when none was. Runs recorded before these measures lack them; they are
not comparable on these columns.

A session takes one to two minutes and spends the lab account's Claude Code usage, not OpenRouter credit
(only the searches it runs do). The cost column is what the sessions report, at API prices.
