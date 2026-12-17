// The reviewer task 33 measured (its review.py, frozen): one Sonnet session compares the draft of a record
// with the records in scope. variant "filter": only the folder the draft is filed in (data/folders.json);
// "all": the whole component. A scope over FULL characters is first cut by path, title and description,
// then what is left is judged in full.
import type { Open } from "../../src/provider.ts";
import { draft, full, group, lines, load, type Rec } from "./records.ts";
import { caseById, FOLDERS } from "./score.ts";

const FULL = 120000;
const chars = (s: string) => [...s].length;

const SYS =
  "You compare the draft of one project record with the records the project already has. Do exactly the step asked, and answer only with the JSON it asks for.";

const PICK = `From each record's path, title and description, pick every record that may (a) answer the same question as the draft, whatever its answer and whatever kind or folder it is in, or (b) state something that would be false if the draft were accepted. Sharing a topic is not enough. When unsure, pick it. Answer {"pick":[numbers]}.

THE DRAFT
`;

const JUDGE = `Here are records in full. For each one, in order and skipping none, write first the question the record as a whole decides or describes ("about", at most 12 words), then why it relates or not ("why", at most 20 words), then one relation with the draft:
- "covers": what the record is about is what the draft is about, and it already says everything that matters in the draft.
- "edit": what the record is about is what the draft is about, but the draft gives another answer or adds something to it: what the draft says belongs inside this record, as an update of it.
- "clash": the record is about something else, but a statement in it would be false if the draft were accepted. A difference both can hold with is not a clash.
- "no": none of these. A record about something else that mentions the draft's subject in a line or an edge case, agreeing with it, is "no": the draft would still be a record of its own. So is a list or a lifecycle with one entry on it.
Answer {"records":[{"n","about","why","relation"}]}.
`;

const RELATIONS = new Set(["covers", "edit", "clash", "no"]);

function check(cond: unknown, why: string): asserts cond {
  if (!cond) throw new Error(why);
}

export default async function review(vars: { case: string }, config: { variant: string; model?: string }, open: Open) {
  const c = caseById(vars.case);
  const folder = FOLDERS[c.id][0];
  let rs: Rec[] = [...load(c.store).values()].filter((r) => config.variant === "all" || group(r.path) === folder);
  const scope = rs.length;
  const s = open({ system: SYS, model: config.model ?? "claude-sonnet-5-5" });
  const d = draft(c.draft);
  let told = false;
  if (chars(full(rs)) > FULL) {
    const pick = await s.ask(PICK + d + "\nRECORDS\n" + lines(rs), (a) => {
      check(Array.isArray(a.pick) && a.pick.every((n: unknown) => Number.isInteger(n) && (n as number) >= 1 && (n as number) <= rs.length), "pick numbers out of range");
      return [...new Set<number>(a.pick)].sort((x, y) => x - y);
    });
    rs = pick.map((n) => rs[n - 1]);
    told = true;
  }
  let res: Record<string, [string, string]> = {};
  if (rs.length) {
    res = await s.ask(JUDGE + (told ? "" : "\nTHE DRAFT\n" + d) + "\nRECORDS\n" + full(rs), (a) => {
      const xs = a.records;
      check(Array.isArray(xs), "no records list");
      const ns = xs.map((x: any) => x.n).sort((p: number, q: number) => p - q);
      check(ns.length === rs.length && ns.every((n: number, i: number) => n === i + 1), "every record exactly once");
      check(xs.every((x: any) => RELATIONS.has(x.relation)), "relation not covers, edit, clash or no");
      return Object.fromEntries(xs.map((x: any) => [rs[x.n - 1].path, [x.relation, String(x.why ?? "")]]));
    });
  }
  return {
    id: c.id,
    variant: config.variant,
    scope,
    picked: rs.map((r) => r.path),
    found: Object.fromEntries(Object.entries(res).filter(([, x]) => x[0] !== "no")),
  };
}
