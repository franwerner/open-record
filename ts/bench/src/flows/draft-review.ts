// draft-review: a reviewer session compares the draft of a record with the records already in scope, as
// task 33 measured it (frozen). One Sonnet session per draft, no tools. Its input is
// {store, kind: decision|spec, folder, draft: {title, description, body}}.
//
// Options: scope "folder" (only the records filed in input.folder) or "component" (the whole component);
// model (default claude-sonnet-5-5). A scope over FULL characters is first cut by path, title and
// description, then what is left is judged in full.
//
// Relations: covers, edit, clash. Outcome: "new" when no record covers or edits the draft, "covered" when
// one covers it, "edit" otherwise.
import type { Benchmark, Case } from "../benchmark.ts";
import { draft, full, group, lines, load, type Rec } from "../fixtures.ts";
import type { Answer, Flow } from "./flow.ts";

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
const HOME = new Set(["covers", "edit"]);

function check(cond: unknown, why: string): asserts cond {
  if (!cond) throw new Error(why);
}

// outcome is the verdict the relations add up to.
export function outcome(records: Answer["records"]): string {
  const home = Object.values(records).filter((r) => HOME.has(r.relation));
  return !home.length ? "new" : home.some((r) => r.relation === "covers") ? "covered" : "edit";
}

function scope(c: Case, b: Benchmark, options: Record<string, any>): Rec[] {
  const all = [...load(c.input.store, b.stores[c.input.store]).values()];
  if (options.scope === "component") return all;
  if (options.scope === "folder") return all.filter((r) => group(r.path) === c.input.folder);
  throw new Error(`draft-review: options.scope must be folder or component, not ${JSON.stringify(options.scope)}`);
}

async function run(c: Case, b: Benchmark, options: Record<string, any>, open: Parameters<Flow["run"]>[3]): Promise<Answer> {
  let rs = scope(c, b, options);
  const inScope = rs.length;
  const s = open({ system: SYS, model: options.model ?? "claude-sonnet-5-5" });
  const d = draft(c.input.draft);
  let told = false;
  if (chars(full(rs)) > FULL) {
    const pick = await s.ask(PICK + d + "\nRECORDS\n" + lines(rs), (a) => {
      check(Array.isArray(a.pick) && a.pick.every((n: unknown) => Number.isInteger(n) && (n as number) >= 1 && (n as number) <= rs.length), "pick numbers out of range");
      return [...new Set<number>(a.pick)].sort((x, y) => x - y);
    });
    rs = pick.map((n) => rs[n - 1]);
    told = true;
  }
  let records: Answer["records"] = {};
  if (rs.length) {
    records = await s.ask(JUDGE + (told ? "" : "\nTHE DRAFT\n" + d) + "\nRECORDS\n" + full(rs), (a) => {
      const xs = a.records;
      check(Array.isArray(xs), "no records list");
      const ns = xs.map((x: any) => x.n).sort((p: number, q: number) => p - q);
      check(ns.length === rs.length && ns.every((n: number, i: number) => n === i + 1), "every record exactly once");
      check(xs.every((x: any) => RELATIONS.has(x.relation)), "relation not covers, edit, clash or no");
      return Object.fromEntries(
        xs.filter((x: any) => x.relation !== "no").map((x: any) => [rs[x.n - 1].path, { relation: x.relation, why: String(x.why ?? "") }]),
      );
    });
  }
  return { records, outcome: outcome(records), meta: { scope: inScope, "read in full": rs.length } };
}

// sameType keeps a covers or edit relation only on a record of the draft's own type — any decision for a
// decision, a spec of the folder the draft is filed in for a spec — and drops the others: the recount
// task 33 found looking at both halves, still to confirm with new cases.
function sameType(a: Answer, c: Case): Answer {
  const own = c.input.kind === "decision" ? "decisions" : c.input.folder;
  const kindOf = (p: string) => (p.startsWith("decisions/") ? "decisions" : group(p));
  const records = Object.fromEntries(Object.entries(a.records).filter(([p, r]) => !(HOME.has(r.relation) && kindOf(p) !== own)));
  return { ...a, records, outcome: outcome(records) };
}

export const draftReview: Flow = { run, rescore: { "same-type": sameType } };
