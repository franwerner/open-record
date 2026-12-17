// A flow is one way the product is exercised: the code that turns a case's input into an answer. Benchmarks
// name a flow in their benchmark.yaml and give it only data; every flow answers in the same shape, so one
// grader (grade.ts) scores them all.
import type { Benchmark, Case } from "../benchmark.ts";
import type { Session, SessionOptions } from "../session.ts";

// Open starts a session as the lab user orlab; the provider closes every session it opened.
export type Open = (o: SessionOptions) => Session;

export interface Answer {
  // Every record the flow returned, with the relation it gave it and why.
  records: Record<string, { relation: string; why?: string }>;
  // The flow's verdict on the case as a whole, when it gives one.
  outcome?: string;
  // Numbers the report averages: scope, records read in full…
  meta?: Record<string, number>;
}

export interface Flow {
  run(c: Case, b: Benchmark, options: Record<string, any>, open: Open): Promise<Answer>;
  // Named rules that recount an answer without a new session (a variant's rescore).
  rescore?: Record<string, (a: Answer, c: Case, b: Benchmark) => Answer>;
}
