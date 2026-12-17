// Running a case's trials: every case of the file, through every variant that runs, as many times as asked,
// several at once. Each trial opens its own sessions as the lab user orlab (session.ts) and closes them;
// what it answered, how long it took, its tokens and its transcript are kept.
import type { Benchmark, Case, Variant } from "./benchmark.ts";
import type { Open } from "./flows/flow.ts";
import { flow } from "./flows/index.ts";
import type { Trial } from "./report.ts";
import { orlabArgv, type SessionOptions, StreamSession, type Turn } from "./session.ts";

export interface Job {
  variant: Variant;
  case: Case;
  trial: number;
}

// A trial as the run's raw results keep it: the trial and its transcript, one list of turns per session.
export interface RawTrial extends Trial {
  transcript: Turn[][];
}

// jobs lists the trials to run: case by case, each variant that runs, trial 1 to k. filter keeps the cases
// whose id or tags match it.
export function jobs(b: Benchmark, k: number, filter?: RegExp): Job[] {
  const cases = b.cases.filter((c) => !filter || filter.test([c.id, ...Object.values(c.tags)].join(" ")));
  const out: Job[] = [];
  for (const c of cases) for (const v of b.variants.filter((x) => !x.of)) for (let t = 1; t <= k; t++) out.push({ variant: v, case: c, trial: t });
  return out;
}

// runTrial runs one job. A failure (a session that ends, a login that expired, an answer never usable) is
// the trial's error, never the run's.
export async function runTrial(b: Benchmark, job: Job, argvOf: (o: SessionOptions) => string[] = orlabArgv): Promise<RawTrial> {
  const sessions: StreamSession[] = [];
  const open: Open = (o) => {
    const s = new StreamSession(argvOf(o));
    sessions.push(s);
    return s;
  };
  const t0 = Date.now();
  const base = { variant: job.variant.name, case: job.case.id, trial: job.trial };
  try {
    const answer = await flow(b.flow).run(job.case, b, job.variant.options, open);
    const tok = [0, 1, 2].map((i) => sessions.reduce((n, s) => n + s.tokens[i], 0)) as [number, number, number];
    return { ...base, answer, sec: Math.round((Date.now() - t0) / 1000), tok, transcript: sessions.map((s) => s.turns) };
  } catch (e) {
    return { ...base, error: e instanceof Error ? e.message : String(e), transcript: sessions.map((s) => s.turns) };
  } finally {
    await Promise.all(sessions.map((s) => s.close()));
  }
}

// pool runs fn over items, at most n at a time, and returns the results in the items' order.
export async function pool<T, R>(items: T[], n: number, fn: (item: T, index: number) => Promise<R>): Promise<R[]> {
  const out: R[] = new Array(items.length);
  let next = 0;
  const worker = async () => {
    while (next < items.length) {
      const i = next++;
      out[i] = await fn(items[i], i);
    }
  };
  await Promise.all(Array.from({ length: Math.max(1, Math.min(n, items.length)) }, worker));
  return out;
}
