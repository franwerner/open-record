// The eval runner: `node harness/run.ts <case> [flags]`, or `scripts/check.sh eval <case>`.
// It reads evals/cases/<role>/<case>.yaml, runs every case through every variant that runs, `trials` times,
// several at once — every session as the lab user orlab —, grades and reports the answers, records the run
// in evals/history/<role>/<case>/ and compares it with the run recorded before it. The raw results, with
// every transcript, go to evals/.runs/ (ignored by git).
//
//   --trials N          trials per case and variant (default: the case file's trials)
//   --concurrency N     trials at once (default 6)
//   --filter REGEX      only the cases whose id or tags match
//   --from FILE         grade a run's raw results (trials.json) again instead of running it
//   --no-record         print the report and the comparison, record nothing
//
// `node harness/run.ts compare <case> [BEFORE.json AFTER.json]` compares two recorded runs: by default the
// last two.
import { spawnSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { type Benchmark, EVALS, load, REPO } from "./benchmark.ts";
import { compare, fingerprint, gitIdentity, read, record, runs } from "./history.ts";
import { summarize } from "./report.ts";
import { jobs, pool, type RawTrial, runTrial } from "./trial.ts";

function fail(msg: string): never {
  process.stderr.write(`eval: ${msg}\n`);
  process.exit(2);
}

const USAGE =
  "usage: run.ts <case> [--trials N] [--concurrency N] [--filter REGEX] [--from FILE] [--no-record]\n       run.ts compare <case> [BEFORE.json AFTER.json]";

function loadCase(name: string | undefined): Benchmark {
  if (!name) fail(USAGE);
  try {
    return load(name);
  } catch (e) {
    fail((e as Error).message);
  }
}

const rel = (p: string) => (p.startsWith(REPO) ? p.slice(REPO.length + 1) : p);

// covered is what decides a case's numbers, for its fingerprint: its file, the evidence its truth came from,
// its flow, the grader and the fixture records.
function covered(b: Benchmark): string[] {
  return [
    b.file,
    join(EVALS, "provenance", b.name),
    join(EVALS, "harness", "flows", `${b.flow}.ts`),
    join(EVALS, "harness", "flows", "flow.ts"),
    join(EVALS, "harness", "grade.ts"),
    join(EVALS, "harness", "fixtures.ts"),
    ...Object.keys(b.stores).map((s) => join(EVALS, "fixtures", s, "records")),
  ];
}

async function runCase(argv: string[]) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      trials: { type: "string" },
      concurrency: { type: "string", default: "6" },
      filter: { type: "string" },
      from: { type: "string" },
      "no-record": { type: "boolean", default: false },
    },
  });
  const b = loadCase(positionals[0]);
  const k = values.trials === undefined ? b.trials : Number(values.trials);
  if (!Number.isInteger(k) || k < 1) fail("--trials must be a whole number of at least 1");
  const n = Number(values.concurrency);
  if (!Number.isInteger(n) || n < 1) fail("--concurrency must be a whole number of at least 1");

  let rawPath: string;
  let raw: { started: string; trials: RawTrial[] };
  if (values.from) {
    rawPath = resolve(values.from);
    raw = JSON.parse(readFileSync(rawPath, "utf8"));
  } else {
    if (spawnSync("sudo", ["-n", "-u", "orlab", "true"]).status !== 0) {
      fail("sessions run as the lab user orlab, and `sudo -n -u orlab true` failed: run evals/lab/setup.sh first (evals/README.md)");
    }
    const todo = jobs(b, k, values.filter === undefined ? undefined : new RegExp(values.filter));
    if (!todo.length) fail(`no case of ${b.name} matches --filter ${values.filter}`);
    const started = new Date();
    process.stderr.write(`${b.name}: ${todo.length} trials, ${n} at a time\n`);
    let done = 0;
    const trials = await pool(todo, n, async (job) => {
      const t = await runTrial(b, job);
      done++;
      process.stderr.write(`  [${done}/${todo.length}] ${t.case} ${t.variant} #${t.trial}: ${t.error ? `error: ${t.error.slice(0, 120)}` : `${t.sec} s`}\n`);
      return t;
    });
    const stamp = started.toISOString().replace(/[-:]/g, "").replace(/\..*/, "Z");
    const out = join(EVALS, ".runs", b.group, b.name, stamp);
    mkdirSync(out, { recursive: true });
    rawPath = join(out, "trials.json");
    raw = { started: started.toISOString(), trials };
    writeFileSync(rawPath, JSON.stringify(raw, null, 1));
  }

  const summary = summarize(b, raw.trials);
  process.stdout.write(`\n# ${b.group}/${b.name} (${b.kind})\n\n${summary.table}\n`);

  const { perTest, ...kept } = summary;
  const run = {
    date: new Date(raw.started).toISOString(),
    benchmark: `${b.group}/${b.name}`,
    ...gitIdentity(REPO),
    fingerprint: fingerprint(covered(b), REPO),
    harness: "evals",
    repeat: Math.max(1, ...raw.trials.map((t) => t.trial)),
    providers: [...new Set(raw.trials.map((t) => t.variant))],
    raw: rel(rawPath),
    summary: kept,
    per_test: perTest,
  };
  const before = runs(b.history).at(-1);
  process.stdout.write(before ? "\n" + compare(read(before), run) : "\nNo earlier run recorded: nothing to compare with.\n");
  if (values["no-record"]) return;
  mkdirSync(b.history, { recursive: true });
  process.stdout.write(`\nrecorded ${rel(record(b.history, run))}\n`);
}

function compareRuns(argv: string[]) {
  const [name, a, c] = argv;
  const b = loadCase(name);
  const pair = a && c ? [resolve(a), resolve(c)] : runs(b.history).slice(-2);
  if (pair.length < 2) fail(`${b.name} has fewer than two recorded runs`);
  process.stdout.write(compare(read(pair[0]), read(pair[1])));
}

if (import.meta.main) {
  const argv = process.argv.slice(2);
  if (argv[0] === "compare") compareRuns(argv.slice(1));
  else await runCase(argv);
}

