import assert from "node:assert/strict";
import { join } from "node:path";
import { test } from "node:test";
import { orlabArgv, quote, StreamSession } from "./session.ts";

const FAKE = join(import.meta.dirname, "testdata", "fake-claude.ts");

function fake(answers: string[]) {
  process.env.FAKE_ANSWERS = JSON.stringify(answers);
  return new StreamSession([process.execPath, FAKE]);
}

test("ask returns what ok makes of the JSON in the answer, and sums the tokens", async () => {
  const s = fake(['Here: {"pick":[2,1,2]} done', '{"records":[]}']);
  assert.deepEqual(await s.ask("first", (a) => a.pick), [2, 1, 2]);
  assert.deepEqual(await s.ask("second", (a) => a.records), []);
  assert.deepEqual(s.tokens, [30, 200, 14]);
  assert.ok((await s.close()) >= 0);
});

test("an unusable answer is asked again, three turns in all, then ask fails", async () => {
  const s = fake(["no json", '{"n":0}', '{"n":5}']);
  assert.equal(await s.ask("step", (a) => {
    if (a.n < 1) throw new Error("n must be positive");
    return a.n;
  }), 5);
  await s.close();

  const t = fake(["a", "b", "c", '{"n":1}']);
  await assert.rejects(t.ask("step", (a) => a.n), /invalid answer: c/);
  await t.close();
});

test("an error result fails the turn", async () => {
  const s = fake(["!error"]);
  await assert.rejects(s.ask("step", (a) => a), /usage limit/);
  await s.close();
});

test("a session that ends before answering fails the turn", async () => {
  const s = new StreamSession([process.execPath, "-e", "process.exit(0)"]);
  await assert.rejects(s.ask("step", (a) => a), /session ended/);
  await s.close();
});

test("the session runs as orlab, with nothing of its own loaded", () => {
  const argv = orlabArgv({ system: "Answer only JSON, don't explain.", model: "claude-sonnet-5-5" });
  assert.deepEqual(argv.slice(0, 6), ["sudo", "-n", "-iu", "orlab", "bash", "-lc"]);
  const cmd = argv[6];
  for (const flag of ["--tools ''", "--strict-mcp-config", "--setting-sources ''", "--no-session-persistence", "--model claude-sonnet-5-5"]) {
    assert.ok(cmd.includes(flag), flag);
  }
  assert.ok(cmd.includes(quote("Answer only JSON, don't explain.")));
  assert.equal(quote("don't"), `'don'\\''t'`);
});
