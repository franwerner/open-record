import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import type { Benchmark, Case } from "./benchmark.ts";
import { grade } from "./grade.ts";

const b = {
  columns: { "finds the record": ["covers", "edit"], clashes: ["clash"] },
  outcomes: ["covered", "edit", "new"],
  outcomeFrom: ["covers", "edit"],
} as unknown as Benchmark;

const c: Case = {
  id: "x",
  tags: {},
  input: {},
  expect: { outcome: "edit", records: { "a.md": ["edit"], "b.md": ["clash"] }, ignore: ["doubt.md"] },
};

test("an answer that finds every record with the right outcome passes", () => {
  const g = grade({ records: { "a.md": { relation: "edit" }, "b.md": { relation: "clash" } }, outcome: "edit" }, c, b);
  assert.equal(g.pass, true);
  assert.equal(g.score, 1);
  assert.deepEqual(g.found, { "finds the record": { got: 1, of: 1 }, clashes: { got: 1, of: 1 } });
});

test("the right outcome on the wrong record is not right", () => {
  const g = grade({ records: { "z.md": { relation: "edit" }, "b.md": { relation: "clash" } }, outcome: "edit" }, c, b);
  assert.equal(g.outcome!.right, false);
  assert.deepEqual(g.missed, ["a.md"]);
  assert.deepEqual(g.extra, ["z.md"]);
  assert.equal(g.pass, false);
  assert.equal(g.score, 1 / 3);
});

test("a doubtful record is neither missed nor extra", () => {
  const g = grade({ records: { "a.md": { relation: "covers" }, "b.md": { relation: "clash" }, "doubt.md": { relation: "edit" } }, outcome: "covered" }, c, b);
  assert.deepEqual(g.extra, []);
  assert.equal(g.outcome!.right, false);
  assert.equal(g.score, 2 / 3);
});

// Every case of every case file is unambiguous enough that its own truth, given as an answer, passes the
// grader: the reference solution an eval task needs.
import { CASES, caseFiles, load } from "./benchmark.ts";
import { isWorkflow } from "./workflow/case.ts";

for (const name of caseFiles().filter((f) => !isWorkflow(join(CASES, f))).map((f) => f.slice(0, -".yaml".length))) {
  test(`every case of ${name} passes with its own truth as the answer`, () => {
    const bench = load(name);
    for (const kase of bench.cases) {
      const records = Object.fromEntries(Object.entries(kase.expect.records).map(([p, r]) => [p, { relation: r[0] }]));
      const g = grade({ records, outcome: kase.expect.outcome }, kase, bench);
      assert.equal(g.pass, true, `${kase.id}: ${JSON.stringify(g)}`);
      assert.equal(g.score, 1, kase.id);
    }
  });
}
