import assert from "node:assert/strict";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, test } from "node:test";
import { caseFiles, CASES, locate } from "../benchmark.ts";
import { isWorkflow, loadWorkflow } from "./case.ts";

const dir = mkdtempSync(join(tmpdir(), "evals-workflow-"));
after(() => rmSync(dir, { recursive: true, force: true }));
const at = { name: "w", group: "conversational", history: join(dir, "h") };

function load(yaml: string) {
  const file = join(dir, "w.yaml");
  writeFileSync(file, yaml);
  return loadWorkflow(file, at);
}

const head = "description: d\nworld: {fixture: shop}\n";

test("a workflow case is a world, steps with their checks, and the checks at the end", () => {
  const c = load(head + `trials: 3
steps:
  - id: update
    say: Change it.
    expect:
      - must: {process: {ran: openrecord record edit}}
      - score: {record: {path: decisions/a/b.md, judge: Does it say 7?}}
expect:
  - must: {files: {unchanged: [src/x.go]}}
`);
  assert.equal(c.trials, 3);
  assert.equal(c.kind, "capability");
  assert.deepEqual(c.steps.map((s) => s.id), ["update"]);
  assert.deepEqual(c.steps[0].expect.map((x) => [x.key, x.weight, x.aspect]), [["update.1", "must", "process"], ["update.2", "score", "record"]]);
  assert.equal(c.steps[0].expect[1].label, "record path=b.md judge=Does it say 7?");
  assert.deepEqual(c.expect.map((x) => x.key), ["end.1"]);
  assert.equal(c.defaults, true);
});

test("anything outside the closed format is refused, naming where and what is allowed", () => {
  const step = (check: string) => head + `steps:\n  - say: x\n    expect:\n      - ${check}\n`;
  assert.throws(() => load(step("must: {proces: {ran: x}}")), /steps\[0\]\.expect\[0\]: proces is not an aspect: process, files, record, store, answer/);
  assert.throws(() => load(step("must: {process: {rann: x}}")), /process has no property rann: ran, never/);
  assert.throws(() => load(step("should: {process: {ran: x}}")), /a check has one key, must or score, not should/);
  assert.throws(() => load(step("must: {files: {only_changed: a.md}}")), /files\.only_changed must be a list of paths/);
  assert.throws(() => load(step("must: {record: {path: a.md}}")), /record needs something to check besides path/);
  assert.throws(() => load(head + "steps:\n  - tlak: x\n"), /the step type must be one of: say/);
  assert.throws(() => load(head + "steps:\n  - say: x\nscript: run.sh\n"), /unknown key script/);
  assert.throws(() => load("description: d\nsteps:\n  - say: x\n"), /world.fixture names a fixture/);
});

test("a talk step names how the conversation ends, and needs the case's person", () => {
  const c = load(head + "person: shop/merchant\nsteps:\n  - id: i\n    talk: Hello\n    until: she is done\n    max_turns: 5\n    expect:\n      - must: {record: {new: true, judge: q}}\n      - score: {conversation: {judge: q}}\n");
  assert.deepEqual([c.steps[0].type, c.steps[0].say, c.steps[0].until, c.steps[0].maxTurns], ["talk", "Hello", "she is done", 5]);
  assert.equal(c.person, "shop/merchant");
  assert.throws(() => load(head + "steps:\n  - talk: Hello\n    until: done\n"), /a talk step needs the case's person/);
  assert.throws(() => load(head + "person: shop/merchant\nsteps:\n  - talk: Hello\n"), /talk needs until/);
  assert.throws(() => load(head + "steps:\n  - say: x\n    expect:\n      - must: {record: {new: true, path: a.md, judge: q}}\n"), /record names either path or new: true/);
});

test("every workflow case in evals/cases/ loads", () => {
  const files = caseFiles().filter((f) => isWorkflow(join(CASES, f)));
  assert.ok(files.length >= 1);
  for (const f of files) {
    const l = locate(f);
    assert.doesNotThrow(() => loadWorkflow(l.file, l), f);
  }
});
