import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { after, test } from "node:test";
import { lint, lintFile } from "./lint.ts";

const top = mkdtempSync(join(tmpdir(), "evals-lint-"));
after(() => rmSync(top, { recursive: true, force: true }));
const root = join(top, "cases");
mkdirSync(join(root, "conversational"), { recursive: true });

function check(yaml: string) {
  const file = join(root, "conversational", "x.yaml");
  writeFileSync(file, yaml);
  return lintFile(file, root);
}

const head = "description: d\nworld: {fixture: shop}\nsteps:\n  - id: s\n    say: hi\n    expect:\n";

test("every case file in evals/cases/ passes the lint", () => {
  assert.deepEqual(lint(), []);
});

test("a wrong aspect is reported on its line", () => {
  const p = check(head + "      - must: {process: {ran: x}}\n      - must: {proces: {ran: x}}\n");
  assert.equal(p.length, 1);
  assert.equal(p[0].line, 8);
  assert.match(p[0].message, /proces is not an aspect/);
});

test("a record the fixture does not have is reported", () => {
  const p = check(head + "      - must: {record: {path: decisions/shopfront/nothing.md, judge: q}}\n");
  assert.equal(p.length, 1);
  assert.equal(p[0].line, 7);
  assert.match(p[0].message, /decisions\/shopfront\/nothing.md is not a record of fixture shop/);
});

test("a fixture that does not exist is reported", () => {
  const p = check("description: d\nworld: {fixture: nowhere}\nsteps:\n  - say: hi\n");
  assert.match(p[0].message, /no fixture nowhere/);
});
