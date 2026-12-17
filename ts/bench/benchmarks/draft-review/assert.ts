// The promptfoo assertion: one answer scored against the truth (score.ts). It passes when the answer gets the
// draft's outcome right (new, covered, edit) and misses no record the truth names. Its named scores are the
// counts of task 33's table, so promptfoo's view sums them per variant.
import { type Answer, score } from "./score.ts";

export default function assertAnswer(output: string, context: { vars: { case: string }; provider?: { label?: string } }) {
  const x: Answer = { tok: [0, 0, 0], sec: 0, ...JSON.parse(output) };
  const s = score(x);
  const pass = s.got === s.want && s.missed.length === 0;
  const reason = `want ${s.want}, got ${s.got}` + (s.missed.length ? `; missed ${s.missed.join(", ")}` : "") + (s.extra.length ? `; extra ${s.extra.join(", ")}` : "");
  return {
    pass,
    score: pass ? 1 : 0,
    reason,
    namedScores: Object.fromEntries(Object.entries(s.counts).map(([k, v]) => [k.replace(" ", "_"), v])),
  };
}
