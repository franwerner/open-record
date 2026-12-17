// The promptfoo assertion every benchmark uses: the shared grader (grade.ts) on one answer. It passes when
// the case passes; its score is the partial credit; its named scores are the report's counts, so promptfoo's
// own viewer sums them per variant.
import { type Benchmark, load } from "./benchmark.ts";
import { grade } from "./grade.ts";

const loaded = new Map<string, Benchmark>();

export default function assertAnswer(output: string, context: { vars: { case: string; benchmark: string } }) {
  const name = context.vars.benchmark;
  if (!loaded.has(name)) loaded.set(name, load(name));
  const b = loaded.get(name)!;
  const c = b.cases.find((x) => x.id === context.vars.case)!;
  const g = grade(JSON.parse(output), c, b);
  const reason = [
    g.outcome && `outcome ${g.outcome.got}, expected ${g.outcome.want}${g.outcome.right ? "" : " (wrong)"}`,
    g.missed.length && `missed ${g.missed.join(", ")}`,
    g.extra.length && `extra ${g.extra.join(", ")}`,
  ].filter(Boolean).join("; ") || "every expected record found";
  const named: Record<string, number> = { extra: g.extra.length };
  for (const [k, v] of Object.entries(g.found)) {
    named[`${k}: found`] = v.got;
    named[`${k}: of`] = v.of;
  }
  return { pass: g.pass, score: g.score, reason, namedScores: named };
}
