// A workflow case: a world to start from, steps that each do one thing and say what they expect, and what is
// expected at the end. The format is closed — every step type, aspect and property is known here — so a
// case needs no code of its own (evals/README.md#workflow-cases).
import { readFileSync } from "node:fs";
import { parse } from "yaml";

// The step types a case may use. change, parallel and use are designed (task 69) and not built yet.
//   say   one message to the agent, and its answer
//   talk  a simulated person (the case's person) converses with the agent from a first message until the
//         conversation's end (until) or max_turns of the person's
export const STEP_TYPES = ["say", "talk"] as const;

// Each aspect and the properties it takes: what is checked, and how.
export const ASPECTS: Record<string, Record<string, "string" | "strings" | "boolean">> = {
  // What the agent did: the commands it ran through Bash.
  process: { ran: "string", never: "string" },
  // Files of the project that changed, by path relative to it.
  files: { only_changed: "strings", unchanged: "strings" },
  // One record of the store, by its coordinate (decisions/… or specs/…), or the records the trial wrote (new).
  record: { path: "string", new: "boolean", exists: "boolean", unchanged: "boolean", judge: "string" },
  // The store as a whole.
  store: { valid: "boolean", no_hand_edits: "boolean" },
  // What the agent answered the person at this step.
  answer: { mentions: "string", not: "string", judge: "string" },
  // The whole conversation of a talk step, the person's messages and the agent's.
  conversation: { judge: "string" },
};

export type Weight = "must" | "score";

export interface Check {
  weight: Weight;
  aspect: string;
  props: Record<string, any>;
  // label is how the check is shown in reports: aspect and properties, short.
  label: string;
  // key tells it apart from every other check of the case: the step's id and its position, or end.N.
  key: string;
}

export interface Step {
  id: string;
  type: (typeof STEP_TYPES)[number];
  // say: the message; talk: the person's first message.
  say: string;
  // talk only: when the conversation is over, as the person understands it, and the most messages the person sends.
  until?: string;
  maxTurns?: number;
  expect: Check[];
}

export interface WorkflowCase {
  name: string;
  file: string;
  group: string;
  history: string;
  description: string;
  kind: "capability" | "regression";
  trials: number;
  world: { fixture: string };
  // person: the simulated person's file, evals/fixtures/<fixture>/people/<name>.md; needed by talk steps.
  person?: string;
  steps: Step[];
  expect: Check[];
  // Checks every case gets unless it turns them off: the store validates, and nothing in it was hand-edited.
  defaults: boolean;
  judgeModel: string;
}

export function isWorkflow(file: string): boolean {
  const raw = parse(readFileSync(file, "utf8"));
  return !!raw && typeof raw === "object" && Array.isArray(raw.steps);
}

// label renders a check the way reports show it: `record path=… judge="…"`.
export function labelOf(aspect: string, props: Record<string, any>): string {
  const parts = Object.entries(props).map(([k, v]) => {
    const short = (x: string) => (x.includes("/") ? x.split("/").at(-1)! : x);
    const text = Array.isArray(v) ? v.map(short).join(",") : k === "path" ? short(String(v)) : String(v);
    return `${k}=${text.length > 60 ? text.slice(0, 57) + "…" : text}`;
  });
  return [aspect, ...parts].join(" ");
}

function fail(where: string, why: string): never {
  throw new Error(`${where}: ${why}`);
}

export function parseCheck(raw: any, where: string, key = where): Check {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) fail(where, "a check is {must: …} or {score: …}");
  const keys = Object.keys(raw);
  if (keys.length !== 1 || (keys[0] !== "must" && keys[0] !== "score")) fail(where, `a check has one key, must or score, not ${keys.join(", ") || "none"}`);
  const weight = keys[0] as Weight;
  const body = raw[weight];
  if (!body || typeof body !== "object" || Object.keys(body).length !== 1) fail(where, `${weight} names one aspect: ${Object.keys(ASPECTS).join(", ")}`);
  const aspect = Object.keys(body)[0];
  const allowed = ASPECTS[aspect];
  if (!allowed) fail(where, `${aspect} is not an aspect: ${Object.keys(ASPECTS).join(", ")}`);
  const props = body[aspect];
  if (!props || typeof props !== "object" || Array.isArray(props) || !Object.keys(props).length) fail(where, `${aspect} needs its properties: ${Object.keys(allowed).join(", ")}`);
  for (const [k, v] of Object.entries(props)) {
    const type = allowed[k];
    if (!type) fail(where, `${aspect} has no property ${k}: ${Object.keys(allowed).join(", ")}`);
    const ok = type === "string" ? typeof v === "string" && v.length > 0 : type === "boolean" ? typeof v === "boolean" : Array.isArray(v) && v.length > 0 && v.every((x) => typeof x === "string");
    if (!ok) fail(where, `${aspect}.${k} must be ${type === "strings" ? "a list of paths" : `a ${type}`}`);
  }
  if (aspect === "record" && (typeof props.path === "string") === (props.new === true)) fail(where, "record names either path or new: true");
  if (aspect === "record" && props.new === true && props.unchanged !== undefined) fail(where, "record new: true has nothing to compare unchanged with");
  if (aspect === "record" && Object.keys(props).length < 2) fail(where, "record needs something to check besides path or new: exists, unchanged or judge");
  return { weight, aspect, props, label: labelOf(aspect, props), key };
}

function checks(raw: any, where: string, prefix: string): Check[] {
  if (raw === undefined) return [];
  if (!Array.isArray(raw)) fail(where, "expect must be a list of checks");
  return raw.map((c, i) => parseCheck(c, `${where}[${i}]`, `${prefix}.${i + 1}`));
}

// loadWorkflow reads and checks a workflow case file; the name, group and history come from load (benchmark.ts).
export function loadWorkflow(file: string, at: { name: string; group: string; history: string }): WorkflowCase {
  const raw = parse(readFileSync(file, "utf8"));
  const known = new Set(["description", "kind", "trials", "world", "person", "steps", "expect", "defaults", "judge_model"]);
  for (const k of Object.keys(raw)) if (!known.has(k)) fail(file, `unknown key ${k}: ${[...known].join(", ")}`);
  if (typeof raw.description !== "string" || !raw.description) fail(file, "description must be a non-empty string");
  const kind = raw.kind ?? "capability";
  if (kind !== "capability" && kind !== "regression") fail(file, "kind must be capability or regression");
  const trials = raw.trials ?? 1;
  if (!Number.isInteger(trials) || trials < 1) fail(file, "trials must be a whole number of at least 1");
  if (typeof raw.world?.fixture !== "string" || !raw.world.fixture) fail(file, "world.fixture names a fixture of evals/fixtures/");
  if (!raw.steps.length) fail(file, "steps must list at least one step");
  const ids = new Set<string>();
  const steps: Step[] = raw.steps.map((s: any, i: number) => {
    const where = `${file}: steps[${i}]`;
    if (!s || typeof s !== "object") fail(where, "a step is a mapping");
    const id = s.id ?? `step-${i + 1}`;
    if (typeof id !== "string" || ids.has(id)) fail(where, `id ${id} is missing or repeated`);
    ids.add(id);
    const type = Object.keys(s).find((k) => k !== "id" && k !== "expect");
    if (!type || !(STEP_TYPES as readonly string[]).includes(type)) fail(where, `the step type must be one of: ${STEP_TYPES.join(", ")}`);
    const allowed = type === "talk" ? ["id", "expect", "talk", "until", "max_turns"] : ["id", "expect", type];
    const extra = Object.keys(s).filter((k) => !allowed.includes(k));
    if (extra.length) fail(where, `unknown key ${extra.join(", ")}`);
    const text = s[type];
    if (typeof text !== "string" || !text) fail(where, `${type} is the ${type === "say" ? "message sent to the agent" : "person's first message"}`);
    const step: Step = { id, type: type as Step["type"], say: text, expect: checks(s.expect, `${where}.expect`, id) };
    if (type === "talk") {
      if (typeof s.until !== "string" || !s.until) fail(where, "talk needs until: when the conversation is over");
      const max = s.max_turns ?? 20;
      if (!Number.isInteger(max) || max < 1) fail(where, "max_turns must be a whole number of at least 1");
      step.until = s.until;
      step.maxTurns = max;
    }
    return step;
  });
  if (raw.person !== undefined && (typeof raw.person !== "string" || !/^[\w-]+\/[\w-]+$/.test(raw.person))) fail(file, "person is <fixture>/<name>, for evals/fixtures/<fixture>/people/<name>.md");
  if (steps.some((s) => s.type === "talk") && !raw.person) fail(file, "a talk step needs the case's person");
  return {
    ...at,
    file,
    description: raw.description,
    kind,
    trials,
    world: { fixture: raw.world.fixture },
    person: raw.person,
    steps,
    expect: checks(raw.expect, `${file}: expect`, "end"),
    defaults: raw.defaults !== false,
    judgeModel: raw.judge_model ?? "claude-sonnet-5-5",
  };
}
