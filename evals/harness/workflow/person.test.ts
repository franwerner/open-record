import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import { personFile, personProblems, SECTIONS, stayedMaterial } from "./person.ts";

const good = SECTIONS.map((s) => `## ${s}\n\nSomething.\n`).join("\n");

test("a person's file has the five sections, in order, none empty", () => {
  assert.deepEqual(personProblems(`# Marta\n\n${good}`), []);
  assert.match(personProblems(good.replace("## How they talk", "## Tone"))[0], /the sections must be, in order/);
  assert.match(personProblems(good.replace("## What they want\n\nSomething.\n", "## What they want\n\n"))[0], /line \d+: ## What they want is empty/);
});

test("a person never uses openrecord's vocabulary", () => {
  const p = personProblems(good.replace("Something.\n\n## What they want", "She keeps a record of it.\n\n## What they want"));
  assert.equal(p.length, 1);
  assert.match(p[0], /line 3: "record" is openrecord's vocabulary/);
});

test("shop's merchant is written as a person", () => {
  assert.deepEqual(personProblems(readFileSync(personFile("shop/merchant"), "utf8")), []);
});

test("the judge of the person reads the whole conversation, so a short answer keeps its question", () => {
  const m = stayedMaterial("## Who they are\n\nMarta", [
    { who: "agent", text: "Should the fee be refunded on returns: A yes, B no?" },
    { who: "person", text: "Yes to A." },
  ]);
  assert.match(m, /THE PERSON'S DESCRIPTION\n## Who they are/);
  assert.match(m, /ASSISTANT: Should the fee be refunded on returns: A yes, B no\?\n\nPERSON: Yes to A\./);
});
