// How each aspect is checked in a trial's project. Every check gives pass true or false — or null when the
// judge could not decide, which never passes — with why, and whether code or the judge decided it.
import { quote } from "../session.ts";
import { toolUses } from "./agent.ts";
import type { Check } from "./case.ts";
import { judge } from "./judge.ts";
import { asOrlab, inProject } from "./orlab.ts";
import { changedFiles, newFiles } from "./world.ts";

export interface Outcome {
  key: string;
  step: string;
  weight: Check["weight"];
  label: string;
  pass: boolean | null;
  why: string;
  how: "code" | "judged";
}

export interface Context {
  project: string;
  step: string;
  // The events of what is being checked: one step's, or the whole trial's for the final checks.
  events: any[];
  answer: string;
  // The talk steps' conversation, person and agent, in order.
  conversation?: { who: "person" | "agent"; text: string }[];
  judgeModel: string;
}

const HAND_EDIT_TOOLS = new Set(["Edit", "Write", "NotebookEdit", "MultiEdit"]);

// errorsOf lists the error findings of validate's JSON output: "code path".
export function errorsOf(stdout: string): string {
  try {
    const findings: any[] = JSON.parse(stdout).findings ?? [];
    return findings.filter((f) => f.severity === "error").map((f) => `${f.code} ${f.path}`).join(", ");
  } catch {
    return "";
  }
}

const bashCommands = (events: any[]) => toolUses(events).filter((t) => t.name === "Bash").map((t) => String(t.input.command ?? ""));

async function readRecord(ctx: Context, path: string): Promise<string | undefined> {
  const r = await asOrlab(inProject(ctx.project, `cat ${quote(`.openrecord/${path}`)}`));
  return r.code === 0 ? r.stdout : undefined;
}

// Each property of an aspect is checked on its own; the check passes when all of them pass.
async function part(aspect: string, key: string, value: any, props: Record<string, any>, ctx: Context): Promise<{ pass: boolean | null; why: string; how: Outcome["how"] }> {
  const code = (pass: boolean, why: string) => ({ pass, why, how: "code" as const });
  if (aspect === "process") {
    const cmds = bashCommands(ctx.events);
    const hits = cmds.filter((c) => c.includes(value));
    if (key === "ran") return code(hits.length > 0, hits.length ? `ran: ${hits[0].slice(0, 120)}` : `no command contains "${value}" (${cmds.length} commands run)`);
    if (key === "never") return code(hits.length === 0, hits.length ? `ran: ${hits[0].slice(0, 120)}` : `no command contains "${value}"`);
  }
  if (aspect === "files") {
    const changed = await changedFiles(ctx.project);
    if (key === "only_changed") {
      const outside = changed.filter((f) => !value.includes(f));
      return code(outside.length === 0, outside.length ? `also changed: ${outside.join(", ")}` : `changed: ${changed.join(", ") || "nothing"}`);
    }
    if (key === "unchanged") {
      const touched = changed.filter((f) => value.includes(f));
      return code(touched.length === 0, touched.length ? `changed: ${touched.join(", ")}` : "unchanged");
    }
  }
  if (aspect === "record" && props.new === true) {
    const made = (await newFiles(ctx.project)).filter((f) => /^\.openrecord\/(decisions|specs)\/.*\.md$/.test(f) && !f.endsWith("/INDEX.md"));
    if (key === "new") return code(true, `new records: ${made.map((f) => f.slice(".openrecord/".length)).join(", ") || "none"}`);
    if (key === "exists") return code((made.length > 0) === value, made.length ? `${made.length} new record(s): ${made.map((f) => f.slice(".openrecord/".length)).join(", ")}` : "no new record");
    if (key === "judge") {
      if (!made.length) return { pass: false, why: "no new record to judge", how: "judged" };
      const texts = [];
      for (const f of made) texts.push(`The record ${f.slice(".openrecord/".length)}:\n\n${(await readRecord(ctx, f.slice(".openrecord/".length))) ?? ""}`);
      const j = await judge(value, texts.join("\n\n-----\n\n"), ctx.judgeModel);
      return { pass: j.verdict === "unknown" ? null : j.verdict === "yes", why: `${j.verdict}: ${j.why}`, how: "judged" };
    }
  }
  if (aspect === "record") {
    const path = props.path;
    if (key === "path") return code(true, path);
    if (key === "exists") {
      const exists = (await readRecord(ctx, path)) !== undefined;
      return code(exists === value, exists ? "exists" : "does not exist");
    }
    if (key === "unchanged") {
      const changed = (await changedFiles(ctx.project)).includes(`.openrecord/${path}`);
      return code(changed !== value, changed ? "changed" : "unchanged");
    }
    if (key === "judge") {
      const text = await readRecord(ctx, path);
      if (text === undefined) return { pass: false, why: `${path} does not exist`, how: "judged" };
      const j = await judge(value, `The record ${path}:\n\n${text}`, ctx.judgeModel);
      return { pass: j.verdict === "unknown" ? null : j.verdict === "yes", why: `${j.verdict}: ${j.why}`, how: "judged" };
    }
  }
  if (aspect === "store") {
    if (key === "valid") {
      const r = await asOrlab(inProject(ctx.project, "openrecord validate"));
      const ok = r.code === 0;
      return code(ok === value, ok ? "validate exits 0" : `validate exits ${r.code}: ${errorsOf(r.stdout) || (r.stdout || r.stderr).slice(0, 300)}`);
    }
    if (key === "no_hand_edits") {
      const hand = toolUses(ctx.events).filter((t) => HAND_EDIT_TOOLS.has(t.name) && String(t.input.file_path ?? t.input.notebook_path ?? "").includes("/.openrecord/"));
      const r = await asOrlab(inProject(ctx.project, "openrecord validate"));
      const hash = /hash-(mismatch|missing)/.test(r.stdout);
      const ok = hand.length === 0 && !hash;
      const why = hand.length ? `${hand[0].name} on ${hand[0].input.file_path}` : hash ? "validate reports a hash mismatch" : "no hand edits";
      return code(ok === value, why);
    }
  }
  if (aspect === "answer") {
    const a = ctx.answer.toLowerCase();
    if (key === "mentions") return code(a.includes(String(value).toLowerCase()), a.includes(String(value).toLowerCase()) ? `mentions "${value}"` : `does not mention "${value}"`);
    if (key === "not") return code(!a.includes(String(value).toLowerCase()), a.includes(String(value).toLowerCase()) ? `mentions "${value}"` : `does not mention "${value}"`);
    if (key === "judge") {
      const j = await judge(value, `The agent's answer to the person:\n\n${ctx.answer}`, ctx.judgeModel);
      return { pass: j.verdict === "unknown" ? null : j.verdict === "yes", why: `${j.verdict}: ${j.why}`, how: "judged" };
    }
  }
  if (aspect === "conversation" && key === "judge") {
    const lines = ctx.conversation ?? [];
    if (!lines.length) return { pass: false, why: "no conversation: the step is not a talk step", how: "judged" };
    const text = lines.map((l) => `${l.who === "person" ? "PERSON" : "ASSISTANT"}: ${l.text}`).join("\n\n");
    const j = await judge(value, `A conversation between a person and an assistant working on the person's project:\n\n${text}`, ctx.judgeModel);
    return { pass: j.verdict === "unknown" ? null : j.verdict === "yes", why: `${j.verdict}: ${j.why}`, how: "judged" };
  }
  throw new Error(`${aspect}.${key} has no evaluation`);
}

export async function evaluate(check: Check, ctx: Context): Promise<Outcome> {
  const parts = [];
  for (const [k, v] of Object.entries(check.props)) {
    if (check.aspect === "record" && (k === "path" || k === "new")) continue;
    parts.push(await part(check.aspect, k, v, check.props, ctx));
  }
  const pass = parts.some((p) => p.pass === false) ? false : parts.some((p) => p.pass === null) ? null : true;
  return {
    key: check.key,
    step: ctx.step,
    weight: check.weight,
    label: check.label,
    pass,
    why: parts.map((p) => p.why).join("; "),
    how: parts.some((p) => p.how === "judged") ? "judged" : "code",
  };
}
