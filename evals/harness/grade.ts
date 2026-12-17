// The one grader every benchmark uses: code, deterministic. It compares a flow's answer with the case's
// truth — which records came out, with which relation, and the outcome — and gives partial credit.
import type { Benchmark, Case } from "./benchmark.ts";
import type { Answer } from "./flows/flow.ts";

export interface Grade {
  // pass: the outcome is right (when the case has one) and no expected record is missing.
  pass: boolean;
  // score: partial credit, from 0 to 1: expected records found, plus the outcome, over how many there are.
  score: number;
  // found: per report column, the expected records of its relations, and how many came out.
  found: Record<string, { got: number; of: number }>;
  outcome?: { want: string; got: string; right: boolean };
  missed: string[];
  // extra: records that came out and the truth neither expects nor ignores.
  extra: string[];
}

export function grade(a: Answer, c: Case, b: Benchmark): Grade {
  const exp = c.expect.records;
  const came = new Set(Object.keys(a.records));
  const found: Grade["found"] = {};
  for (const [title, rels] of Object.entries(b.columns)) {
    const of = Object.keys(exp).filter((p) => exp[p].some((r) => rels.includes(r)));
    found[title] = { got: of.filter((p) => came.has(p)).length, of: of.length };
  }
  const missed = Object.keys(exp).filter((p) => !came.has(p)).sort();
  const extra = [...came].filter((p) => !(p in exp) && !c.expect.ignore.includes(p)).sort();
  let outcome: Grade["outcome"];
  if (c.expect.outcome !== undefined) {
    const got = a.outcome ?? "";
    // The outcome must rest on an expected record: the records returned with a relation it is built from
    // must include one the truth expects with such a relation.
    const basis = Object.entries(a.records).filter(([, r]) => b.outcomeFrom.includes(r.relation)).map(([p]) => p);
    const rests = !basis.length || basis.some((p) => exp[p]?.some((r) => b.outcomeFrom.includes(r)));
    outcome = { want: c.expect.outcome, got, right: got === c.expect.outcome && rests };
  }
  const total = Object.keys(exp).length + (outcome ? 1 : 0);
  const earned = Object.keys(exp).length - missed.length + (outcome?.right ? 1 : 0);
  return {
    pass: (outcome?.right ?? true) && missed.length === 0,
    score: total ? earned / total : 1,
    found,
    outcome,
    missed,
    extra,
  };
}
