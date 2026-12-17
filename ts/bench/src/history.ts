// The history of a benchmark's runs: ts/bench/benchmarks/<name>/history/, one JSON file per recorded run
// (the source of truth for its numbers) and a README.md with one row per run. Two runs compare cleanly when
// they share the fingerprint: a hash of the benchmark's own files (cases, truth, protocol, scoring).
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { appendFileSync, existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { cell, type Summary } from "./summary.ts";

export interface RunRecord {
  date: string;
  benchmark: string;
  version: string;
  commit: string;
  dirty: boolean;
  fingerprint: string;
  promptfoo: string;
  repeat: number;
  providers: string[];
  raw: string;
  summary: Omit<Summary, "perTest">;
  per_test: unknown[];
}

// fingerprint is the first 12 hex characters of a sha256 over every file of the benchmark's folder but its
// history and its tests: each path relative to the folder, then its bytes, in path order.
export function fingerprint(dir: string): string {
  const h = createHash("sha256");
  const files = (readdirSync(dir, { recursive: true }) as string[])
    .filter((f) => !f.startsWith("history") && !f.endsWith(".test.ts") && existsSync(join(dir, f)) && !isDir(join(dir, f)))
    .sort();
  for (const f of files) h.update(f + "\n").update(readFileSync(join(dir, f)));
  return h.digest("hex").slice(0, 12);
}

const isDir = (p: string) => {
  try {
    readdirSync(p);
    return true;
  } catch {
    return false;
  }
};

// gitIdentity is `git describe --tags --always --dirty`, the full HEAD, and whether tracked files changed.
export function gitIdentity(repo: string): { version: string; commit: string; dirty: boolean } {
  try {
    const git = (...a: string[]) => execFileSync("git", ["-C", repo, ...a], { encoding: "utf8" }).trim();
    const version = git("describe", "--tags", "--always", "--dirty");
    return { version, commit: git("rev-parse", "HEAD"), dirty: version.endsWith("-dirty") };
  } catch {
    return { version: "unknown", commit: "unknown", dirty: false };
  }
}

const README = `# History

One row per recorded run of this benchmark; the JSON file is the source of truth for its numbers. Runs
compare cleanly only when they share the fingerprint (ts/bench/README.md#history).

| Run | Date | Version | Repeat | Fingerprint | Headline |
| --- | --- | --- | --- | --- | --- |
`;

// record writes the run to dir/<date>.json, or the first free <date>-N.json, and appends its row to
// dir/README.md. It returns the file's path.
export function record(dir: string, r: RunRecord): string {
  const day = r.date.slice(0, 10);
  let name = `${day}.json`;
  for (let n = 2; existsSync(join(dir, name)); n++) name = `${day}-${n}.json`;
  writeFileSync(join(dir, name), JSON.stringify(r, null, 1) + "\n", { flag: "wx" });
  const readme = join(dir, "README.md");
  if (!existsSync(readme)) writeFileSync(readme, README);
  appendFileSync(readme, `| [${name}](${name}) | ${r.date} | ${r.version} | ${r.repeat} | ${r.fingerprint} | ${r.summary.headline} |\n`);
  return join(dir, name);
}

// runs lists the recorded runs of dir, oldest first.
export function runs(dir: string): string[] {
  if (!existsSync(dir)) return [];
  return readdirSync(dir)
    .filter((f) => f.endsWith(".json"))
    .map((f) => join(dir, f))
    .sort((a, b) => read(a).date.localeCompare(read(b).date) || a.localeCompare(b));
}

export const read = (path: string): RunRecord => JSON.parse(readFileSync(path, "utf8"));

// compare renders two runs side by side, cell by cell, as "before → after" where they differ.
export function compare(before: RunRecord, after: RunRecord): string {
  const names = [...new Set(after.summary.rows.flatMap((r) => Object.keys(r.cells)))];
  const out = [
    `Comparing ${before.date} (${before.version}) → ${after.date} (${after.version})`,
  ];
  if (before.fingerprint !== after.fingerprint) {
    out.push(`warning: the fingerprints differ (${before.fingerprint} → ${after.fingerprint}): the cases, truth, protocol or scoring changed`);
  }
  out.push("", `| | ${names.join(" | ")} |`, `| --- |${names.map(() => " --- |").join("")}`);
  for (const row of after.summary.rows) {
    const old = before.summary.rows.find((r) => r.label === row.label);
    const cells = names.map((n) => {
      const a = old?.cells[n];
      const b = row.cells[n];
      if (!b) return "";
      if (!a) return `${cell(b)} (new)`;
      return a.got === b.got && a.of === b.of ? cell(b) : `${cell(a)} → ${cell(b)}`;
    });
    out.push(`| ${row.label} | ${cells.join(" | ")} |`);
  }
  out.push("", `errors: ${before.summary.errors} → ${after.summary.errors}`);
  return out.join("\n") + "\n";
}
