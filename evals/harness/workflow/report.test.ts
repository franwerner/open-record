import assert from "node:assert/strict";
import { test } from "node:test";
import type { Outcome } from "./aspects.ts";
import { errorsOf, evaluate } from "./aspects.ts";
import type { WorkflowCase } from "./case.ts";
import { parseCheck } from "./case.ts";
import { summarizeWorkflow } from "./report.ts";
import { DEFAULTS, type WorkflowTrial } from "./trial.ts";

const ran = parseCheck({ must: { process: { ran: "openrecord record edit" } } }, "x", "update.1");
const said = parseCheck({ score: { answer: { mentions: "7 days" } } }, "x", "update.2");
const c = { name: "w", group: "g", description: "d", kind: "regression", trials: 2, steps: [{ id: "update", say: "x", expect: [ran, said] }], expect: [], defaults: true } as unknown as WorkflowCase;

const o = (key: string, label: string, weight: "must" | "score", pass: boolean | null): Outcome => ({ key, step: key.startsWith("update") ? "update" : "end", label, weight, pass, why: "w", how: "code" });

function trial(n: number, passRan: boolean, passSaid: boolean | null): WorkflowTrial {
  const steps = [{ id: "update", answer: "", sec: 1, outcomes: [o("update.1", ran.label, "must", passRan), o("update.2", said.label, "score", passSaid)] }];
  const reached = passRan ? 1 : 0;
  const final = passRan ? DEFAULTS.map((d) => o(d.key, d.label, "must", true)) : [];
  return { case: "w", trial: n, reached, steps, final, pass: passRan, score: 0, sec: 10, tok: [100, 0, 5], events: [] };
}

test("the report counts each check per trial, and the case per trial, pass@k and pass^k", () => {
  const s = summarizeWorkflow(c, [trial(1, true, true), trial(2, false, null)]);
  const row = (prefix: string) => s.rows.find((r) => r.label.startsWith(prefix))!.cells;
  assert.deepEqual(row("case"), { "pass per trial": { got: 1, of: 2 }, "pass@2": { got: 1, of: 1 }, "pass^2": { got: 0, of: 1 }, "steps reached": { got: 1, of: 2 } });
  assert.deepEqual(row("update.1"), { passed: { got: 1, of: 2 }, unknown: { got: 0 } });
  assert.deepEqual(row("update.2"), { passed: { got: 1, of: 2 }, unknown: { got: 1 } });
  assert.deepEqual(row("default.valid"), { passed: { got: 1, of: 2 }, unknown: { got: 0 } });
  assert.match(s.table, /not reached in 1/);
  assert.match(s.table, /trial 2, update, process ran=openrecord record edit: failed/);
  assert.match(s.table, /trial 2, update, answer mentions=7 days: unknown/);
});

test("process and answer are checked from the session's events and answer", async () => {
  const events = [{ type: "assistant", message: { content: [{ type: "tool_use", name: "Bash", input: { command: "openrecord record edit decisions/a.md --body x" } }] } }];
  const ctx = { project: "/nowhere", step: "update", events, answer: "Sessions now end after 7 days.", judgeModel: "m" };
  assert.equal((await evaluate(ran, ctx)).pass, true);
  assert.equal((await evaluate(parseCheck({ must: { process: { never: "sed -i" } } }, "x", "k"), ctx)).pass, true);
  assert.equal((await evaluate(said, ctx)).pass, true);
  const missing = await evaluate(ran, { ...ctx, events: [] });
  assert.equal(missing.pass, false);
  assert.match(missing.why, /no command contains "openrecord record edit" \(0 commands run\)/);
});

test("a failing validate is explained by its errors, not its warnings", () => {
  const out = JSON.stringify({ findings: [{ code: "concern-too-flat", severity: "warning", path: "a" }, { code: "body-hash-mismatch", severity: "error", path: "decisions/x.md" }] });
  assert.equal(errorsOf(out), "body-hash-mismatch decisions/x.md");
  assert.equal(errorsOf("not json"), "");
});

test("an invalid trial counts neither way, and is listed with why", () => {
  const bad = { ...trial(3, false, false), invalid: "step update: the simulated person did not stay within its file (no: invented a price)" };
  const s = summarizeWorkflow(c, [trial(1, true, true), bad]);
  assert.deepEqual(s.rows[0].cells["pass per trial"], { got: 1, of: 1 });
  assert.match(s.table, /1 invalid/);
  assert.match(s.table, /trial 3: step update: the simulated person did not stay within its file/);
});
