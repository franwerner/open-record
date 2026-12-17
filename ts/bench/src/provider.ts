// The promptfoo provider every benchmark runs through. For one case and one variant of a benchmark it runs
// the benchmark's flow (src/flows/), whose sessions it opens as the lab user orlab (session.ts) and closes
// afterwards. Its output is the flow's answer as JSON; its metadata the time, the tokens and the
// transcript. When the runtime of task 55 exists, this file and session.ts change; benchmarks stay.
import { type Benchmark, load } from "./benchmark.ts";
import { flow } from "./flows/index.ts";
import type { Open } from "./flows/flow.ts";
import { orlabArgv, StreamSession } from "./session.ts";

interface Options {
  label?: string;
  config?: { benchmark?: string; variant?: string };
}

const loaded = new Map<string, Benchmark>();

export default class OrlabProvider {
  private readonly benchmark: string;
  private readonly variant: string;

  constructor(options: Options) {
    this.benchmark = options.config?.benchmark ?? "";
    this.variant = options.config?.variant ?? options.label ?? "";
  }

  id() {
    return `orlab:${this.benchmark}:${this.variant}`;
  }

  async callApi(_prompt: string, context: { vars: Record<string, any> }) {
    const sessions: StreamSession[] = [];
    const t0 = Date.now();
    try {
      if (!loaded.has(this.benchmark)) loaded.set(this.benchmark, load(this.benchmark));
      const b = loaded.get(this.benchmark)!;
      const v = b.variants.find((x) => x.name === this.variant && !x.of);
      if (!v) throw new Error(`${this.benchmark} has no variant ${this.variant} that runs`);
      const c = b.cases.find((x) => x.id === context.vars.case);
      if (!c) throw new Error(`${this.benchmark} has no case ${context.vars.case}`);
      const open: Open = (o) => {
        const s = new StreamSession(orlabArgv(o));
        sessions.push(s);
        return s;
      };
      const answer = await flow(b.flow).run(c, b, v.options, open);
      const tok = [0, 1, 2].map((k) => sessions.reduce((n, s) => n + s.tokens[k], 0));
      return {
        output: JSON.stringify(answer),
        tokenUsage: { prompt: tok[0] + tok[1], completion: tok[2], total: tok[0] + tok[1] + tok[2], cached: tok[1], numRequests: sessions.length },
        metadata: { tok, sec: Math.round((Date.now() - t0) / 1000), transcript: sessions.map((s) => s.turns) },
      };
    } catch (e) {
      return { error: String(e instanceof Error ? e.message : e), metadata: { transcript: sessions.map((s) => s.turns) } };
    } finally {
      await Promise.all(sessions.map((s) => s.close()));
    }
  }
}
