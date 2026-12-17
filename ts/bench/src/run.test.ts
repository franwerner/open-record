import assert from "node:assert/strict";
import { test } from "node:test";
import { load } from "./benchmark.ts";
import { promptfooConfig, trials } from "./run.ts";

const b = load("draft-review");

test("the promptfoo config has one provider per variant that runs and one test per case", () => {
  const cfg = promptfooConfig(b);
  assert.deepEqual(cfg.providers.map((p) => p.label), ["filter", "all"]);
  assert.equal(cfg.tests.length, 24);
  assert.deepEqual(cfg.tests[0].vars, { case: "c01", benchmark: "draft-review" });
  assert.match(cfg.tests[0].description, /^c01 shop decision choose repeat$/);
});

test("a failed assertion is still an answer; only failureReason 2 or a provider error is an error", () => {
  const output = JSON.stringify({ records: {}, outcome: "new" });
  const raw = {
    results: {
      results: [
        { provider: { label: "all" }, vars: { case: "c01" }, repeatIndex: 1, success: false, failureReason: 1, error: "outcome new, expected covered", response: { output, metadata: { sec: 3, tok: [1, 2, 3] } } },
        { provider: { label: "all" }, vars: { case: "c02" }, repeatIndex: 0, failureReason: 2, error: "boom", response: {} },
        { provider: { label: "all" }, vars: { case: "c03" }, repeatIndex: 0, response: { error: "session ended" } },
      ],
    },
  };
  const [a, e1, e2] = trials(raw);
  assert.deepEqual(a, { variant: "all", case: "c01", trial: 2, answer: { records: {}, outcome: "new" }, error: undefined, sec: 3, tok: [1, 2, 3] });
  assert.equal(e1.error, "boom");
  assert.equal(e2.error, "session ended");
  assert.equal(e2.answer, undefined);
});
