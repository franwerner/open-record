// The runner's path from a promptfoo results file to the table: task 33's answers, shaped as promptfoo
// writes them, come out as task 33's table.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { reduce } from "../../src/run.ts";
import summarize from "./report.ts";

const answers = JSON.parse(readFileSync(join(import.meta.dirname, "data", "answers-33.json"), "utf8"));

function promptfooResults() {
  return {
    results: {
      results: answers.map((x: any, i: number) => ({
        provider: { id: `orlab:claude-session:${x.variant}`, label: x.variant },
        vars: { case: x.id },
        repeatIndex: x.run - 1,
        testIdx: i,
        // promptfoo puts a failed assertion's reason in error, with failureReason 1: still an answer.
        success: i % 2 === 0,
        failureReason: i % 2 === 0 ? 0 : 1,
        error: i % 2 === 0 ? undefined : "want covered, got edit",
        response: { output: JSON.stringify({ id: x.id, variant: x.variant, scope: x.scope, picked: x.picked, found: x.found }), metadata: { tok: x.tok, sec: x.sec } },
      })).concat([{ provider: { label: "all" }, vars: { case: "c01" }, repeatIndex: 2, error: "session ended", failureReason: 2, response: { error: "session ended" } }]),
    },
  };
}

test("a promptfoo results file of task 33's answers gives task 33's table", () => {
  const s = summarize(reduce(promptfooResults()));
  const row = (label: string) => s.rows.find((r) => r.label === label)!.cells;
  assert.deepEqual(row("filter")["finds the record"], { got: 30, of: 34 });
  assert.deepEqual(row("filter")["already covered"], { got: 12, of: 16 });
  assert.deepEqual(row("all")["new"], { got: 9, of: 14 });
  assert.deepEqual(row("all")["extra"], { got: 10 });
  assert.deepEqual(row("all, same type")["clashes"], { got: 4, of: 14 });
  assert.equal(s.errors, 1);
  assert.deepEqual(new Set(reduce(promptfooResults()).map((r) => r.repeat)), new Set([0, 1, 2]));
  assert.equal(s.stats!.filter["max sec"], 23);
  assert.match(s.table, /\| With filter \(the chosen folder\) \| 30 of 34 \| 12 of 16 \| 18 of 18 \| 14 of 14 \| 1 \| 4 of 14 \|/);
});
