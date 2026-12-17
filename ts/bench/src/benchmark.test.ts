import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, test } from "node:test";
import { load as loadFrom } from "./benchmark.ts";

const root = mkdtempSync(join(tmpdir(), "bench-benchmarks-"));
after(() => rmSync(root, { recursive: true, force: true }));
const name = "b";
const dir = join(root, name);
const load = (n: string) => loadFrom(n, root);

function write(yaml: string) {
  mkdirSync(dir, { recursive: true });
  writeFileSync(join(dir, "benchmark.yaml"), yaml);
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
});

test("a wrong benchmark file is refused with the reason", () => {
  write(base + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: covered}\n");
  assert.throws(() => load(name), /expect.outcome covered is not in report.outcomes/);
  write(base + "cases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n  - id: x\n    input: {}\n    expect: {outcome: new}\n");
  assert.throws(() => load(name), /case x is declared twice/);
  write(base + "variants:\n  - {name: b, of: nothing, rescore: same-type}\ncases:\n  - id: x\n    input: {}\n    expect: {outcome: new}\n");
  assert.throws(() => load(name), /of names no variant that runs/);
});
