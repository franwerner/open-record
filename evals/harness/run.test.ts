import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { load } from "./benchmark.ts";
import { group, load as loadRecords } from "./fixtures.ts";
import { jobs, pool, runTrial } from "./trial.ts";

const b = load("draft-review");

test("jobs lists every case through every variant that runs, trial by trial", () => {
  const all = jobs(b, 2);
  assert.equal(all.length, 24 * 2 * 2);
  assert.deepEqual(all.slice(0, 4).map((j) => [j.case.id, j.variant.name, j.trial]), [
    ["c01", "filter", 1], ["c01", "filter", 2], ["c01", "all", 1], ["c01", "all", 2],
  ]);
  assert.ok(all.every((j) => !j.variant.of), "a recounting variant opens no session");
});

test("--filter keeps the cases whose id or tags match", () => {
  assert.deepEqual([...new Set(jobs(b, 1, /^c0[12] /).map((j) => j.case.id))], ["c01", "c02"]);
  assert.equal(new Set(jobs(b, 1, /medicore/).map((j) => j.case.id)).size, 12);
});

test("pool runs at most n at a time and keeps the order", async () => {
  let running = 0;
  let most = 0;
  const out = await pool([5, 1, 4, 2, 3], 2, async (x) => {
    running++;
    most = Math.max(most, running);
    await new Promise((r) => setTimeout(r, x * 3));
    running--;
    return x * 10;
  });
  assert.deepEqual(out, [50, 10, 40, 20, 30]);
  assert.equal(most, 2);
});

test("a trial whose session fails keeps the error, never stops the run", async () => {
  const [job] = jobs(b, 1, /^c02 /);
  const t = await runTrial(b, job, () => [process.execPath, "-e", "process.exit(0)"]);
  assert.equal(t.case, "c02");
  assert.equal(t.answer, undefined);
  assert.match(t.error!, /session ended/);
  assert.deepEqual(t.transcript, [[]]);
});

test("a trial answered by a session gives the flow's answer, its tokens and its transcript", async () => {
  const [job] = jobs(b, 1, /^c02 /);
  const fake = join(import.meta.dirname, "testdata", "fake-claude.ts");
  const inScope = [...loadRecords("shop", "shopfront").values()].filter((r) => group(r.path) === job.case.input.folder);
  const judged = inScope.map((r, i) => ({ n: i + 1, about: "x", why: "y", relation: r.path.endsWith("transactional-email-provider.md") ? "covers" : "no" }));
  process.env.FAKE_ANSWERS = JSON.stringify([JSON.stringify({ records: judged })]);
  const t = await runTrial(b, job, () => [process.execPath, fake]);
  assert.equal(t.error, undefined, t.error);
  assert.deepEqual(Object.keys(t.answer!.records), ["decisions/shopfront/integration/notifications/transactional-email-provider.md"]);
  assert.equal(t.answer!.outcome, "covered");
  assert.equal(t.answer!.meta!.scope, inScope.length);
  assert.deepEqual(t.tok, [15, 100, 7]);
  assert.equal(t.transcript[0].length, 1);
});
