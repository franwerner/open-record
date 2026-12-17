// The scorer reproduces task 33's table from the answers task 33 measured (data/answers-33.json, the
// frozen question over both halves): implementar/datos-33/mediciones.md, numbers as its score.py and
// same_type.py printed them.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { test } from "node:test";
import { type Answer, table } from "./score.ts";

const answers: Answer[] = JSON.parse(readFileSync(join(import.meta.dirname, "data", "answers-33.json"), "utf8"));

const row = (home: number, covered: number, edit: number, nw: number, extra: number, clash: number) => ({
  "home found": home, "home of": 34,
  "right covered": covered, "of covered": 16,
  "right edit": edit, "of edit": 18,
  "right new": nw, "of new": 14,
  extra,
  "clash found": clash, "clash of": 14,
});

test("the scorer reproduces task 33's table from its answers", () => {
  const t = table(answers);
  assert.deepEqual(t.get("filter"), row(30, 12, 18, 14, 1, 4));
  assert.deepEqual(t.get("all"), row(34, 16, 17, 9, 10, 7));
  assert.deepEqual(t.get("all, same type"), row(34, 16, 18, 13, 4, 4));
});

test("an answer that errored counts in no row", () => {
  const broken = answers.map((x) => ({ ...x, error: "session ended" }));
  for (const counts of table(broken).values()) assert.ok(Object.values(counts).every((n) => n === 0));
});
