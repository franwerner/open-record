// The benchmark runner: `node src/run.ts <benchmark> [flags]`, or `scripts/check.sh bench <benchmark>`.
// It reads benchmarks/<benchmark>/benchmark.yaml, writes the promptfoo config for it (one provider per
// variant that runs, one test per case, the shared assertion), runs promptfoo — every session as the lab
// user orlab —, grades and reports the answers, records the run in benchmarks/<benchmark>/history/ and
// compares it with the run recorded before it.
//
//   --trials N          trials per case and variant (default: the benchmark's trials)
//   --concurrency N     sessions at once (default 6)
//   --filter REGEX      only the cases whose id and tags match (promptfoo's --filter-pattern)
//   --from FILE         grade a promptfoo results file instead of running promptfoo, dated when it ran
//   --no-record         print the report and the comparison, record nothing
//
// `node src/run.ts compare <benchmark> [BEFORE.json AFTER.json]` compares two recorded runs: by default the
// last two.
import { spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { BENCH, type Benchmark, load, REPO } from "./benchmark.ts";
import { compare, fingerprint, gitIdentity, read, record, runs } from "./history.ts";
import { summarize, type Trial } from "./report.ts";

function fail(msg: string): never {
  process.stderr.write(`bench: ${msg}\n`);
  process.exit(2);
}

const USAGE =
  "usage: run.ts <benchmark> [--trials N] [--concurrency N] [--filter REGEX] [--from FILE] [--no-record]\n       run.ts compare <benchmark> [BEFORE.json AFTER.json]";

function benchmark(name: string | undefined): Benchmark {
  if (!name) fail(USAGE);
  if (!existsSync(join(BENCH, "benchmarks", name, "benchmark.yaml"))) fail(`no benchmark ${name}: benchmarks/${name}/benchmark.yaml is missing`);
  try {
    return load(name);
  } catch (e) {
    fail((e as Error).message);
  }
}

// promptfoo keeps its database, logs and settings inside ts/bench, never in the person's home, and
// reports nothing outside.
const promptfooEnv = {
  ...process.env,
  PROMPTFOO_CONFIG_DIR: join(BENCH, ".promptfoo"),
  PROMPTFOO_DISABLE_TELEMETRY: "1",
  PROMPTFOO_DISABLE_UPDATE: "1",
  PROMPTFOO_DISABLE_SHARING: "1",
};

// promptfooConfig is the config one run of the benchmark needs.
export function promptfooConfig(b: Benchmark) {
  return {
    description: b.name,
    prompts: ["{{case}}"],
    providers: b.variants
      .filter((v) => !v.of)
      .map((v) => ({ id: `file://${join(BENCH, "src", "provider.ts")}`, label: v.name, config: { benchmark: b.name, variant: v.name } })),
    tests: b.cases.map((c) => ({
      description: [c.id, ...Object.values(c.tags)].join(" "),
      vars: { case: c.id, benchmark: b.name },
    })),
    defaultTest: { assert: [{ type: "javascript", value: `file://${join(BENCH, "src", "assert.ts")}` }] },
  };
}

// trials turns promptfoo's results file into the trials the report grades. promptfoo's error field also
// holds a failed assertion's reason (failureReason 1); only failureReason 2, or the provider's error, is an
// error.
export function trials(raw: any): Trial[] {
  return raw.results.results.map((r: any) => {
    const error = r.response?.error || (r.failureReason === 2 ? r.error || "error" : undefined);
    const out = r.response?.output;
    return {
      variant: r.provider?.label ?? r.provider?.id,
      case: String(r.vars?.case),
      trial: Number(r.repeatIndex ?? 0) + 1,
      answer: !error && typeof out === "string" ? JSON.parse(out) : undefined,
      error: error || (typeof out === "string" ? undefined : "no output"),
      sec: r.response?.metadata?.sec,
      tok: r.response?.metadata?.tok,
    };
  });
}

async function runBenchmark(argv: string[]) {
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
  const b = benchmark(positionals[0]);
  const k = values.trials === undefined ? b.trials : Number(values.trials);
  if (!Number.isInteger(k) || k < 1) fail("--trials must be a whole number of at least 1");

  let rawPath: string;
  if (values.from) {
    rawPath = resolve(values.from);
  } else {
    if (spawnSync("sudo", ["-n", "-u", "orlab", "true"]).status !== 0) {
      fail("sessions run as the lab user orlab, and `sudo -n -u orlab true` failed: run e2e-ai/lab/setup.sh first (e2e-ai/README.md)");
    }
    const stamp = new Date().toISOString().replace(/[-:]/g, "").replace(/\..*/, "Z");
    const out = join(BENCH, ".runs", b.name, stamp);
    mkdirSync(out, { recursive: true });
    writeFileSync(join(out, "promptfooconfig.json"), JSON.stringify(promptfooConfig(b), null, 1));
    rawPath = join(out, "results.json");
    const args = ["eval", "-c", "promptfooconfig.json", "--no-cache", "--no-table", "--no-progress-bar", "--repeat", String(k), "-j", values.concurrency!, "-o", rawPath];
    if (values.filter) args.push("--filter-pattern", values.filter);
    const pf = spawnSync(join(BENCH, "node_modules", ".bin", "promptfoo"), args, { cwd: out, env: promptfooEnv, stdio: "inherit" });
    // promptfoo exits 100 when a case failed its assertion: the benchmark still ran.
    if (pf.status !== 0 && pf.status !== 100) fail(`promptfoo exited ${pf.status}`);
  }

  const raw = JSON.parse(readFileSync(rawPath, "utf8"));
  const ts = trials(raw);
  const summary = summarize(b, ts);
  process.stdout.write(`\n# ${b.name} (${b.kind})\n\n${summary.table}\n`);

  const ran = values.from && raw.results?.timestamp ? new Date(raw.results.timestamp) : new Date();
  const pfVersion = JSON.parse(readFileSync(join(BENCH, "node_modules", "promptfoo", "package.json"), "utf8")).version;
  const covered = [
    b.dir,
    join(BENCH, "src", "flows", `${b.flow}.ts`),
    join(BENCH, "src", "flows", "flow.ts"),
    join(BENCH, "src", "grade.ts"),
    join(BENCH, "src", "fixtures.ts"),
    ...Object.keys(b.stores).map((s) => join(REPO, "fixtures", s, "records")),
  ];
  const { perTest, ...kept } = summary;
  const run = {
    date: ran.toISOString(),
    benchmark: b.name,
    ...gitIdentity(REPO),
    fingerprint: fingerprint(covered, REPO),
    promptfoo: pfVersion,
    repeat: Math.max(1, ...ts.map((t) => t.trial)),
    providers: [...new Set(ts.map((t) => t.variant))],
    raw: rawPath.startsWith(REPO) ? rawPath.slice(REPO.length + 1) : rawPath,
    summary: kept,
    per_test: perTest,
  };
  const history = join(b.dir, "history");
  const before = runs(history).at(-1);
  process.stdout.write(before ? "\n" + compare(read(before), run) : "\nNo earlier run recorded: nothing to compare with.\n");
  if (values["no-record"]) return;
  mkdirSync(history, { recursive: true });
  process.stdout.write(`\nrecorded ${record(history, run).slice(REPO.length + 1)}\n`);
}

function compareRuns(argv: string[]) {
  const [name, a, c] = argv;
  const b = benchmark(name);
  const pair = a && c ? [resolve(a), resolve(c)] : runs(join(b.dir, "history")).slice(-2);
  if (pair.length < 2) fail(`${b.name} has fewer than two recorded runs`);
  process.stdout.write(compare(read(pair[0]), read(pair[1])));
}

if (import.meta.main) {
  const argv = process.argv.slice(2);
  if (argv[0] === "compare") compareRuns(argv.slice(1));
  else await runBenchmark(argv);
}
