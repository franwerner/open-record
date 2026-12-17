// The shared grader and report, reading benchmarks/draft-review/benchmark.yaml, give task 33's table from
// the answers task 33 measured (benchmarks/draft-review/provenance/answers-33.json): the numbers its
// score.py and same_type.py printed (implementar/datos-33/mediciones.md).
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { load } from "./benchmark.ts";
import { summarize, type Trial } from "./report.ts";

const b = load("draft-review");
const answers = JSON.parse(readFileSync(join(b.dir, "provenance", "answers-33.json"), "utf8"));

export const trials33: Trial[] = answers.map((x: any) => ({
  variant: x.variant,
  case: x.id,
  trial: x.run,
  sec: x.sec,
  tok: x.tok,
  answer: {
    records: Object.fromEntries(Object.entries(x.found).map(([p, r]: [string, any]) => [p, { relation: r[0], why: r[1] }])),
    outcome: (() => {
      const home = Object.values(x.found).filter((r: any) => r[0] === "covers" || r[0] === "edit") as any[];
      return !home.length ? "new" : home.some((r) => r[0] === "covers") ? "covered" : "edit";
    })(),
    meta: { scope: x.scope, "read in full": x.picked.length },
  },
}));

const row = (found: number, covered: number, edit: number, nw: number, extra: number, clash: number) => ({
  "finds the record": { got: found, of: 34 },
  clashes: { got: clash, of: 14 },
  covered: { got: covered, of: 16 },
  edit: { got: edit, of: 18 },
  new: { got: nw, of: 14 },
  extra: { got: extra },
});

const pick = (cells: Record<string, unknown>) =>
  Object.fromEntries(Object.entries(cells).filter(([k]) => !k.startsWith("pass")));

test("the shared grader gives task 33's table from task 33's answers", () => {
  const s = summarize(b, trials33);
  const cells = (label: string) => pick(s.rows.find((r) => r.label === label)!.cells);
  assert.deepEqual(cells("filter"), row(30, 12, 18, 14, 1, 4));
  assert.deepEqual(cells("all"), row(34, 16, 17, 9, 10, 7));
  assert.deepEqual(cells("all, same type"), row(34, 16, 18, 13, 4, 4));
  assert.equal(s.errors, 0);
  assert.equal(s.stats!.filter["max sec"], 23);
});

test("pass@k counts a case passed in any trial, pass^k one passed in all", () => {
  const s = summarize(b, trials33);
  const filter = s.rows.find((r) => r.label === "filter")!.cells;
  assert.ok(filter["pass@k"].got >= filter["pass^k"].got);
  assert.equal(filter["pass@k"].of, 24);
  assert.equal(filter["pass per trial"].of, 48);
});

test("an errored trial counts in no column and is reported as an error", () => {
  const broken = trials33.map((t) => ({ ...t, answer: undefined, error: "session ended" }));
  const s = summarize(b, broken);
  assert.equal(s.errors, 96);
  for (const r of s.rows) assert.equal(r.cells["finds the record"].got, 0);
});
