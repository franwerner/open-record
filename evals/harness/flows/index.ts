// The flows a benchmark.yaml may name.
import { draftReview } from "./draft-review.ts";
import type { Flow } from "./flow.ts";
import { impactReview } from "./impact-review.ts";

export const FLOWS: Record<string, Flow> = {
  "draft-review": draftReview,
  "impact-review": impactReview,
};

export function flow(name: string): Flow {
  const f = FLOWS[name];
  if (!f) throw new Error(`no flow ${name}: one of ${Object.keys(FLOWS).join(", ")}`);
  return f;
}
