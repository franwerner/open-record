import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, test } from "node:test";
import { load as loadFrom } from "./benchmark.ts";

const top = mkdtempSync(join(tmpdir(), "evals-cases-"));
after(() => rmSync(top, { recursive: true, force: true }));
const root = join(top, "cases");
const name = "b";
const load = (n: string) => loadFrom(n, root);

function write(yaml: string) {
  mkdirSync(join(root, "conversational"), { recursive: true });
  writeFileSync(join(root, "conversational", `${name}.yaml`), yaml);
}

const base = `description: d
flow: draft-review
stores: {shop: shopfront}
report: {outcomes: [new, edit]}
`;

test("a benchmark file is data: variants, cases and their truth", () => {
  write(base + `variants:
  - {name: a, options: {scope: folder}}
  - {name: b, of: a, rescore: same-type}
cases:
  - id: x
    input: {store: shop}
    expect: {outcome: edit, records: {r.md: [covers, edit], s.md: clash}, ignore: [t.md]}
`);
  const b = load(name);
  assert.equal(b.kind, "capability");
  assert.equal(b.trials, 1);
  assert.deepEqual(b.cases[0].expect, { outcome: "edit", records: { "r.md": ["covers", "edit"], "s.md": ["clash"] }, ignore: ["t.md"] });
  assert.equal(b.variants[1].of, "a");
  assert.equal(b.group, "conversational");
  assert.equal(b.history, join(top, "history", "conversational", "b"));
  assert.equal(loadFrom("conversational/b", root).name, "b");
});

test("a case is found by its name, and refused when two folders hold it", () => {
  write(base + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n");
  mkdirSync(join(root, "worker"), { recursive: true });
  writeFileSync(join(root, "worker", "b.yaml"), "");
  assert.throws(() => load("b"), /case b is ambiguous: conversational\/b.yaml, worker\/b.yaml; name its folder too/);
  assert.equal(load("conversational/b").group, "conversational");
  rmSync(join(root, "worker"), { recursive: true });
  assert.throws(() => load("nothing"), /no case nothing/);
});

test("a wrong benchmark file is refused with the reason", () => {
  write(base + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: covered}\n");
  assert.throws(() => load(name), /expect.outcome covered is not in report.outcomes/);
  write(base + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n  - id: x\n    input: {}\n    expect: {outcome: new}\n");
  assert.throws(() => load(name), /case x is declared twice/);
  write(base + "variants:\n  - {name: b, of: nothing, rescore: same-type}\ncases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n");
  assert.throws(() => load(name), /of names no variant that runs/);
});
