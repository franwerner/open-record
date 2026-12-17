// Scoring of the reviewer's answers against the truth: gold.json (Opus read every record twice before any
// reviewer ran) and judge.json (Opus judged, blind and twice, what earlier reviewers returned). A relation
// counts when three of the four votes agree (two of two when the judge never saw the record); one or two
// votes make it doubtful, and a doubtful record counts neither way.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { group } from "./records.ts";

const DATA = join(import.meta.dirname, "data");
const json = (f: string) => JSON.parse(readFileSync(join(DATA, f), "utf8"));

export interface Case {
  id: string;
  store: string;
  kind: "decision" | "spec";
  half: "choose" | "confirm";
  type: string;
  target: string | null;
  draft: { title: string; description: string; body: string };
}

// One reviewer answer: the shape protocol.ts returns and task 33's r-*.json files hold.
export interface Answer {
  id: string;
  variant: string;
  run?: number;
  scope: number;
  picked: string[];
  found: Record<string, [string, string]>;
  tok: [number, number, number];
  sec: number;
  error?: string;
}

export const CASES: Case[] = json("cases.json");
export const FOLDERS: Record<string, [string, string]> = json("folders.json");
const GOLD: Record<string, Record<string, Record<string, [string, string]>>> = json("gold.json");
const JUDGE: Record<string, Record<string, Record<string, [string, boolean, string]>>> = json("judge.json");
const BY_ID = new Map(CASES.map((c) => [c.id, c]));
export const caseById = (id: string) => {
  const c = BY_ID.get(id);
  if (!c) throw new Error(`no case ${id}`);
  return c;
};

const HOME = new Set(["covers", "edit"]);

export interface Truth {
  home: Map<string, Set<string>>;
  clash: Set<string>;
  doubt: Set<string>;
}

export function truth(id: string): Truth {
  const g0 = GOLD[id] ?? {};
  const j0 = JUDGE[id] ?? {};
  const home = new Map<string, Set<string>>();
  const clash = new Set<string>();
  const doubt = new Set<string>();
  for (const p of new Set([...Object.keys(g0), ...Object.keys(j0)])) {
    const g = Object.values(g0[p] ?? {}).map((x) => x[0]);
    const j = Object.values(j0[p] ?? {});
    const w = [
      ...g.filter((x) => HOME.has(x)).map((x) => (x === "covers" ? "covers" : "edit")),
      ...j.filter((x) => x[0] !== "own").map((x) => (x[0] === "already" ? "covers" : "edit")),
    ];
    const c = g.filter((x) => x === "clash").length + j.filter((x) => x[0] === "own" && x[1]).length;
    const need = j.length ? 3 : 2;
    if (w.length >= need) {
      const covers = w.filter((x) => x === "covers").length;
      const edits = w.length - covers;
      home.set(p, covers === edits ? new Set(w) : new Set([covers > edits ? "covers" : "edit"]));
    } else if (c >= need) clash.add(p);
    else if (w.length + c) doubt.add(p);
  }
  return { home, clash, doubt };
}

export type Want = "new" | "covered" | "edit";

// The counts one answer adds to its row of the table.
export interface Counts {
  "home found": number;
  "home of": number;
  "clash found": number;
  "clash of": number;
  extra: number;
  "right covered": number;
  "of covered": number;
  "right edit": number;
  "of edit": number;
  "right new": number;
  "of new": number;
}

export interface Scored {
  counts: Counts;
  want: Want;
  got: Want;
  missed: string[];
  extra: string[];
}

const kindOf = (p: string) => (p.startsWith("dec") ? "decisions" : group(p));

// score compares one answer with the truth. sameType keeps a covers or edit relation only on a record of
// the draft's own type (any decision for a decision; the folder the draft is filed in otherwise), and
// drops the others: the recount task 33 found looking at both halves (its same_type.py).
export function score(x: Answer, sameType = false): Scored {
  const c = caseById(x.id);
  const t = truth(x.id);
  const own = c.kind === "decision" ? "decisions" : FOLDERS[c.id][0];
  const f = new Map(
    Object.entries(x.found).filter(([p, r]) => !(sameType && HOME.has(r[0]) && kindOf(p) !== own)),
  );
  const fh = [...f].filter(([, r]) => HOME.has(r[0])).map(([p]) => p);
  const want: Want = !t.home.size
    ? "new"
    : [...t.home.values()].some((r) => r.size === 1 && r.has("covers"))
      ? "covered"
      : "edit";
  const got: Want = !fh.length ? "new" : fh.some((p) => f.get(p)![0] === "covers") ? "covered" : "edit";
  const right = got === want && (want === "new" || fh.some((p) => t.home.has(p)));
  const extra = [...f.keys()].filter((p) => !t.home.has(p) && !t.clash.has(p) && !t.doubt.has(p));
  const counts: Counts = {
    ...zero(),
    "home found": [...t.home.keys()].filter((p) => f.has(p)).length,
    "home of": t.home.size,
    "clash found": [...t.clash].filter((p) => f.has(p)).length,
    "clash of": t.clash.size,
    extra: extra.length,
  };
  counts[`of ${want}`] = 1;
  counts[`right ${want}`] = right ? 1 : 0;
  const missed = [...t.home.keys(), ...t.clash].filter((p) => !f.has(p)).sort();
  return { counts, want, got, missed, extra: extra.sort() };
}

export function add(a: Counts, b: Counts): Counts {
  const out = { ...a };
  for (const k of KEYS) out[k] += b[k];
  return out;
}

const KEYS: (keyof Counts)[] = [
  "home found", "home of", "clash found", "clash of", "extra",
  "right covered", "of covered", "right edit", "of edit", "right new", "of new",
];

export const zero = (): Counts => Object.fromEntries(KEYS.map((k) => [k, 0])) as unknown as Counts;

// The three rows of task 33's table, from answers of both variants.
export const ROWS = [
  { label: "filter", title: "With filter (the chosen folder)", variant: "filter", sameType: false },
  { label: "all", title: "No filter (the whole component)", variant: "all", sameType: false },
  { label: "all, same type", title: "No concern filter, same type", variant: "all", sameType: true },
] as const;

export function table(answers: Answer[]): Map<string, Counts> {
  const out = new Map<string, Counts>();
  for (const row of ROWS) {
    let n = zero();
    for (const x of answers) if (x.variant === row.variant && !x.error) n = add(n, score(x, row.sameType).counts);
    out.set(row.label, n);
  }
  return out;
}
