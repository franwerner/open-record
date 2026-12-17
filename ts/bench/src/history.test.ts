import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, test } from "node:test";
import { compare, fingerprint, type RunRecord, read, record, runs } from "./history.ts";

const scratch = mkdtempSync(join(tmpdir(), "bench-history-"));
after(() => rmSync(scratch, { recursive: true, force: true }));

const run = (date: string, found: number, fp = "abc"): RunRecord => ({
  date, benchmark: "b", version: "v1", commit: "c", dirty: false, fingerprint: fp, promptfoo: "0.128.0",
  repeat: 2, providers: ["x"], raw: "r.json",
  summary: { headline: `found ${found}`, table: "", rows: [{ label: "x", cells: { found: { got: found, of: 34 }, extra: { got: 1 } } }], errors: 0 },
  per_test: [],
});

test("record writes one file per run, never over another, and a README row each", () => {
  const dir = join(scratch, "h1");
  mkdirSync(dir);
  const a = record(dir, run("2026-12-16T10:00:00.000Z", 30));
  const b = record(dir, run("2026-12-16T11:00:00.000Z", 31));
  assert.match(a, /2026-12-16\.json$/);
  assert.match(b, /2026-12-16-2\.json$/);
  assert.equal(read(b).summary.headline, "found 31");
  const readme = readFileSync(join(dir, "README.md"), "utf8");
  assert.equal(readme.match(/^\| \[2026-12-16/gm)?.length, 2);
  assert.deepEqual(runs(dir), [a, b]);
});

test("compare shows changed cells as before → after, and warns when the fingerprints differ", () => {
  const same = compare(run("2026-12-16T10:00:00Z", 30), run("2026-12-16T11:00:00Z", 32));
  assert.match(same, /\| x \| 30 of 34 → 32 of 34 \| 1 \|/);
  assert.doesNotMatch(same, /warning/);
  assert.match(compare(run("d1", 30, "aaa"), run("d2", 30, "bbb")), /warning: the fingerprints differ \(aaa → bbb\)/);
});

test("the fingerprint changes with any file it covers but history and tests", () => {
  const dir = join(scratch, "fp");
  mkdirSync(join(dir, "history"), { recursive: true });
  writeFileSync(join(dir, "benchmark.yaml"), "a: 1");
  writeFileSync(join(scratch, "flow.ts"), "x");
  const paths = [dir, join(scratch, "flow.ts")];
  const fp = fingerprint(paths, scratch);
  writeFileSync(join(dir, "history", "x.json"), "{}");
  writeFileSync(join(dir, "a.test.ts"), "");
  assert.equal(fingerprint(paths, scratch), fp);
  writeFileSync(join(scratch, "flow.ts"), "y");
  assert.notEqual(fingerprint(paths, scratch), fp);
  writeFileSync(join(scratch, "flow.ts"), "x");
  writeFileSync(join(dir, "benchmark.yaml"), "a: 2");
  assert.notEqual(fingerprint(paths, scratch), fp);
});
