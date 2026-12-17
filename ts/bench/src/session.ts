// A Claude Code session a benchmark talks to, turn by turn, as the lab user orlab: `claude -p` with no tools,
// MCP servers, settings or history, in an empty directory of orlab's home, over stream-json. The same
// session the measurements under implementar/datos-*/ ran by hand (their lib.py). When the runtime of task 55
// exists, it replaces this file and the protocols that use Session stay as they are.
import { type ChildProcessWithoutNullStreams, spawn } from "node:child_process";
import { createInterface } from "node:readline";

// Session is what a benchmark's protocol sees of a session: ask one turn, get its JSON answer.
export interface Session {
  // ask sends text as the next user turn and returns ok(the JSON object the answer holds). When the answer
  // holds no JSON object, or ok throws, the session is told why and asked the same step again, up to three
  // turns in all; then ask throws.
  ask<T>(text: string, ok: (answer: any) => T): Promise<T>;
}

export interface SessionOptions {
  system: string;
  model: string;
}

// Tokens is [new input (uncached plus cache writes), cached input read, output], summed over every turn.
export type Tokens = [number, number, number];

// quote is POSIX shell single-quoting, as Python's shlex.quote.
export const quote = (s: string) => (/^[\w@%+=:,./-]+$/.test(s) ? s : `'${s.replaceAll("'", `'\\''`)}'`);

// orlabArgv is the command that starts the session: sudo as orlab, a login shell, `claude -p`.
export function orlabArgv(o: SessionOptions): string[] {
  const claude = [
    "claude -p --model", quote(o.model),
    "--tools '' --strict-mcp-config --setting-sources '' --no-session-persistence",
    "--system-prompt", quote(o.system),
    "--input-format stream-json --output-format stream-json --verbose",
  ].join(" ");
  return ["sudo", "-n", "-iu", "orlab", "bash", "-lc", `mkdir -p ~/bench-empty && cd ~/bench-empty && exec ${claude}`];
}

const TURN_MS = 5 * 60 * 1000;

// Turn is one exchange of the transcript: the characters sent and the answer received.
export interface Turn {
  sent: number;
  answer: string;
}

export class StreamSession implements Session {
  readonly tokens: Tokens = [0, 0, 0];
  // turns is the session's transcript, kept with the run's raw results to read when a grade looks wrong.
  readonly turns: Turn[] = [];
  private readonly started = Date.now();
  private readonly proc: ChildProcessWithoutNullStreams;
  private readonly lines: AsyncIterator<string>;

  // argv starts the process; tests pass a fake `claude` here, benchmarks use orlabArgv.
  constructor(argv: string[]) {
    this.proc = spawn(argv[0], argv.slice(1), { stdio: ["pipe", "pipe", "ignore"] as any }) as ChildProcessWithoutNullStreams;
    this.proc.on("error", () => {});
    this.lines = createInterface({ input: this.proc.stdout })[Symbol.asyncIterator]();
  }

  private async turn(text: string): Promise<string> {
    this.proc.stdin.write(JSON.stringify({ type: "user", message: { role: "user", content: text } }) + "\n");
    let timer: NodeJS.Timeout | undefined;
    const timeout = new Promise<never>((_, reject) => {
      timer = setTimeout(() => reject(new Error(`no answer in ${TURN_MS / 1000} s`)), TURN_MS);
    });
    try {
      for (;;) {
        const next = await Promise.race([this.lines.next(), timeout]);
        if (next.done) throw new Error("session ended");
        let d: any;
        try {
          d = JSON.parse(next.value);
        } catch {
          continue;
        }
        if (d.type !== "result") continue;
        if (d.is_error) throw new Error(String(d.result));
        const u = d.usage ?? {};
        this.tokens[0] += (u.input_tokens ?? 0) + (u.cache_creation_input_tokens ?? 0);
        this.tokens[1] += u.cache_read_input_tokens ?? 0;
        this.tokens[2] += u.output_tokens ?? 0;
        return String(d.result ?? "");
      }
    } finally {
      clearTimeout(timer);
    }
  }

  async ask<T>(text: string, ok: (answer: any) => T): Promise<T> {
    let u = text;
    let last = "";
    for (let i = 0; i < 3; i++) {
      last = await this.turn(u);
      this.turns.push({ sent: u.length, answer: last });
      try {
        const a = last.indexOf("{");
        const b = last.lastIndexOf("}");
        if (a < 0 || b < a) throw new Error("no JSON object in the answer");
        return ok(JSON.parse(last.slice(a, b + 1)));
      } catch (e) {
        u = `That answer cannot be used: ${String(e)}. Do the same step again and answer only with the JSON it asks for.`;
      }
    }
    throw new Error("invalid answer: " + last.slice(0, 200));
  }

  // close ends the session and returns how long it lasted, in whole seconds.
  async close(): Promise<number> {
    this.proc.stdin.end();
    if (this.proc.exitCode === null && this.proc.signalCode === null) {
      const exited = new Promise((r) => this.proc.once("exit", r));
      this.proc.kill();
      await exited;
    }
    return Math.round((Date.now() - this.started) / 1000);
  }
}
