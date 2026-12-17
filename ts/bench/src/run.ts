// The benchmark runner: `node src/run.ts <benchmark> [flags]`, or `scripts/check.sh bench <benchmark>`.
// It runs the benchmark's promptfoo config (benchmarks/<benchmark>/promptfooconfig.yaml), whose provider
// opens every session as the lab user orlab; summarizes the results with the benchmark's report.ts;
// records the run in benchmarks/<benchmark>/history/; and compares it with the run recorded before it.
//
//   --repeat N          run every test N times (default 2)
//   --concurrency N     sessions at once (default 6)
//   --filter REGEX      only the tests whose description matches (promptfoo's --filter-pattern)
//   --from FILE         summarize a promptfoo results file instead of running promptfoo, dated when it ran
//   --no-record         print the table and the comparison, record nothing
//
// `node src/run.ts compare <benchmark> [BEFORE.json AFTER.json]` compares two recorded runs: by default the
// last two.
import { execFileSync, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync } from "node:fs";
import { basename, join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { compare, fingerprint, gitIdentity, read, record, runs } from "./history.ts";
import type { Result, Summarize } from "./summary.ts";

const BENCH = resolve(import.meta.dirname, "..");
const REPO = resolve(BENCH, "../..");

function fail(msg: string): never {
  process.stderr.write(`bench: ${msg}\n`);
  process.exit(2);
}

function benchDir(name: string | undefined): string {
  if (!name) fail("usage: run.ts <benchmark> [--repeat N] [--concurrency N] [--filter REGEX] [--from FILE] [--no-record]\n       run.ts compare <benchmark> [BEFORE.json AFTER.json]");
  const dir = join(BENCH, "benchmarks", name);
  if (!existsSync(join(dir, "promptfooconfig.yaml"))) fail(`no benchmark ${name}: ${dir}/promptfooconfig.yaml is missing`);
  return dir;
}

// promptfoo keeps its database, logs and settings inside ts/bench, never in the developer's home, and
// reports nothing outside.
const promptfooEnv = {
  ...process.env,
  PROMPTFOO_CONFIG_DIR: join(BENCH, ".promptfoo"),
  PROMPTFOO_DISABLE_TELEMETRY: "1",
  PROMPTFOO_DISABLE_UPDATE: "1",
  PROMPTFOO_DISABLE_SHARING: "1",
};

// reduce turns promptfoo's results file into the results a report reads. promptfoo's error field also holds
// a failed assertion's reason (failureReason 1); only failureReason 2, or the provider's error, is an error.
export function reduce(raw: any): Result[] {
  return raw.results.results.map((r: any) => ({
    provider: r.provider?.label ?? r.provider?.id,
    vars: Object.fromEntries(Object.entries(r.vars ?? {}).filter(([k]) => !k.startsWith("__"))),
    repeat: Number(r.repeatIndex ?? r.vars?.__repeatIndex ?? 0),
    output: typeof r.response?.output === "string" ? r.response.output : undefined,
    error: r.response?.error || (r.failureReason === 2 ? r.error || "error" : undefined),
    metadata: r.response?.metadata,
  }));
}

async function runBenchmark(argv: string[]) {
  const { values, positionals } = parseArgs({
    args: argv,
    allowPositionals: true,
    options: {
      repeat: { type: "string", default: "2" },
      concurrency: { type: "string", default: "6" },
      filter: { type: "string" },
      from: { type: "string" },
      "no-record": { type: "boolean", default: false },
    },
  });
  const name = positionals[0];
  const dir = benchDir(name);
  const repeat = Number(values.repeat);
  if (!Number.isInteger(repeat) || repeat < 1) fail("--repeat must be a whole number of at least 1");

  let rawPath: string;
  if (values.from) {
    rawPath = resolve(values.from);
  } else {
    const who = spawnSync("sudo", ["-n", "-u", "orlab", "true"]);
    if (who.status !== 0) fail("sessions run as the lab user orlab, and `sudo -n -u orlab true` failed: run e2e-ai/lab/setup.sh first (e2e-ai/README.md)");
    const stamp = new Date().toISOString().replace(/[-:]/g, "").replace(/\..*/, "Z");
    const out = join(BENCH, ".runs", name!, stamp);
    mkdirSync(out, { recursive: true });
    rawPath = join(out, "results.json");
    const args = ["eval", "-c", "promptfooconfig.yaml", "--no-cache", "--no-table", "--no-progress-bar", "--repeat", String(repeat), "-j", values.concurrency!, "-o", rawPath];
    if (values.filter) args.push("--filter-pattern", values.filter);
    const pf = spawnSync(join(BENCH, "node_modules", ".bin", "promptfoo"), args, { cwd: dir, env: promptfooEnv, stdio: "inherit" });
    // promptfoo exits 100 when an assertion failed: the benchmark still ran.
    if (pf.status !== 0 && pf.status !== 100) fail(`promptfoo exited ${pf.status}`);
  }

  const raw = JSON.parse(readFileSync(rawPath, "utf8"));
  const results = reduce(raw);
  const summarize: Summarize = (await import(join(dir, "report.ts"))).default;
  const summary = summarize(results);
  process.stdout.write(`\n# ${name}\n\n${summary.table}\n`);

  const id = gitIdentity(REPO);
  const pfVersion = JSON.parse(readFileSync(join(BENCH, "node_modules", "promptfoo", "package.json"), "utf8")).version;
  const { perTest, ...kept } = summary;
  // A run summarized again with --from keeps the time promptfoo ran it.
  const ran = values.from && raw.results?.timestamp ? new Date(raw.results.timestamp) : new Date();
  const run = {
    date: ran.toISOString(),
    benchmark: name!,
    ...id,
    fingerprint: fingerprint(dir),
    promptfoo: pfVersion,
    repeat: Math.max(1, ...results.map((r) => r.repeat + 1)),
    providers: [...new Set(results.map((r) => r.provider))],
    raw: rawPath.startsWith(REPO) ? rawPath.slice(REPO.length + 1) : basename(rawPath),
    summary: kept,
    per_test: perTest,
  };
  const history = join(dir, "history");
  const before = runs(history).at(-1);
  if (before) process.stdout.write("\n" + compare(read(before), run));
  else process.stdout.write("\nNo earlier run recorded: nothing to compare with.\n");
  if (values["no-record"]) return;
  mkdirSync(history, { recursive: true });
  process.stdout.write(`\nrecorded ${record(history, run).slice(REPO.length + 1)}\n`);
}

function compareRuns(argv: string[]) {
  const [name, a, b] = argv;
  const dir = benchDir(name);
  let pair: string[];
  if (a && b) pair = [resolve(a), resolve(b)];
  else {
    pair = runs(join(dir, "history")).slice(-2);
    if (pair.length < 2) fail(`${name} has fewer than two recorded runs`);
  }
  process.stdout.write(compare(read(pair[0]), read(pair[1])));
}

if (import.meta.main) {
  const argv = process.argv.slice(2);
  if (argv[0] === "compare") compareRuns(argv.slice(1));
  else await runBenchmark(argv);
}
