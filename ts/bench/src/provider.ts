// The promptfoo provider every benchmark uses. It launches sessions as they run today, always as the lab
// user orlab:
//
//   mode "claude-session": the benchmark's protocol (config.protocol, a module in the benchmark's folder)
//     talks to `claude -p` sessions the provider opens (session.ts); the answer is what the protocol returns.
//   mode "impact-review": `openrecord impact --for-review` in config.project, with the test's vars `files`
//     and `context`; the answer is the command's JSON.
//
// When the runtime (task 55) exists, only this provider changes; the cases, protocols and scoring stay.
import { resolve } from "node:path";
import { impactReview } from "./impact-review.ts";
import { orlabArgv, type Session, type SessionOptions, StreamSession } from "./session.ts";

// Open starts a session for a protocol; the provider closes every session it opened.
export type Open = (o: SessionOptions) => Session;

// A protocol is the default export of config.protocol.
export type Protocol = (vars: Record<string, any>, config: Record<string, any>, open: Open) => Promise<unknown>;

interface Options {
  id?: string;
  label?: string;
  config?: Record<string, any>;
}

export default class OrlabProvider {
  private readonly config: Record<string, any>;
  private readonly name: string;

  constructor(options: Options) {
    this.config = options.config ?? {};
    this.name = options.label ?? this.config.mode ?? "orlab";
  }

  id() {
    return `orlab:${this.config.mode}:${this.name}`;
  }

  async callApi(_prompt: string, context: { vars: Record<string, any> }) {
    try {
      if (this.config.mode === "impact-review") return await this.impactReview(context.vars);
      if (this.config.mode === "claude-session") return await this.claudeSession(context.vars);
      throw new Error(`unknown mode ${JSON.stringify(this.config.mode)}: "claude-session" or "impact-review"`);
    } catch (e) {
      return { error: String(e instanceof Error ? e.message : e) };
    }
  }

  private async claudeSession(vars: Record<string, any>) {
    // The runner starts promptfoo in the benchmark's folder: the protocol path is relative to it.
    const mod = await import(resolve(process.cwd(), this.config.protocol));
    const protocol: Protocol = mod.default;
    const sessions: StreamSession[] = [];
    const open: Open = (o) => {
      const s = new StreamSession(orlabArgv(o));
      sessions.push(s);
      return s;
    };
    const t0 = Date.now();
    try {
      const answer = await protocol(vars, this.config, open);
      const tok = [0, 1, 2].map((k) => sessions.reduce((n, s) => n + s.tokens[k], 0));
      return {
        output: JSON.stringify(answer),
        tokenUsage: { prompt: tok[0] + tok[1], completion: tok[2], total: tok[0] + tok[1] + tok[2], cached: tok[1], numRequests: sessions.length },
        metadata: { tok, sec: Math.round((Date.now() - t0) / 1000), sessions: sessions.length },
      };
    } finally {
      await Promise.all(sessions.map((s) => s.close()));
    }
  }

  private async impactReview(vars: Record<string, any>) {
    const files = Array.isArray(vars.files) ? vars.files : String(vars.files).split(/\s+/).filter(Boolean);
    const { output, sec } = await impactReview({ project: this.config.project, files, context: String(vars.context) });
    return { output: JSON.stringify(output), metadata: { sec } };
  }
}
