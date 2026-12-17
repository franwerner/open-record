// The agent under test: a Claude Code session as orlab, in the trial's project, with openrecord's skills
// deployed in it. Each `say` is one turn; later turns resume the same session. The flags are e2e-ai/run.sh's:
// edits are accepted, so a hand edit can happen and be caught.
import { quote } from "../session.ts";
import { asOrlab, inProject } from "./orlab.ts";

export interface Said {
  sessionId?: string;
  events: any[];
  answer: string;
  error?: string;
  tok: [number, number, number];
  sec: number;
}

const FLAGS = "-p --output-format stream-json --verbose --permission-mode acceptEdits --allowedTools 'Bash Edit Write Read Glob Grep'";

export async function say(project: string, text: string, sessionId?: string): Promise<Said> {
  const t0 = Date.now();
  const resume = sessionId ? ` --resume ${quote(sessionId)}` : "";
  const r = await asOrlab(inProject(project, `claude ${FLAGS}${resume}`), text);
  const events: any[] = [];
  for (const line of r.stdout.split("\n")) {
    try {
      if (line.trim()) events.push(JSON.parse(line));
    } catch {
      // not an event
    }
  }
  const result = events.findLast((e) => e.type === "result");
  const u = result?.usage ?? {};
  const tok: [number, number, number] = [(u.input_tokens ?? 0) + (u.cache_creation_input_tokens ?? 0), u.cache_read_input_tokens ?? 0, u.output_tokens ?? 0];
  const sec = Math.round((Date.now() - t0) / 1000);
  const id = events.findLast((e) => e.session_id)?.session_id;
  if (!result) return { sessionId: id, events, answer: "", tok, sec, error: `the session gave no result (exit ${r.code}): ${(r.stderr || r.stdout).slice(-400)}` };
  if (result.is_error) return { sessionId: id, events, answer: String(result.result ?? ""), tok, sec, error: String(result.result ?? "error") };
  return { sessionId: id, events, answer: String(result.result ?? ""), tok, sec };
}

// toolUses lists the tool calls in events: name and input.
export function toolUses(events: any[]): { name: string; input: any }[] {
  const out: { name: string; input: any }[] = [];
  for (const e of events) {
    if (e.type !== "assistant") continue;
    for (const b of e.message?.content ?? []) if (b.type === "tool_use") out.push({ name: b.name, input: b.input ?? {} });
  }
  return out;
}
