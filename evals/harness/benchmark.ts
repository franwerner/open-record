// An eval case is one file of data, evals/cases/<role>/<name>.yaml: which flow runs, on which fixture,
// with which variants and how many trials, and its cases, each with what should come out. No case has code
// of its own: the flows (harness/flows/), the grader (grade.ts) and the report (report.ts) are shared.
// The format is described in evals/README.md#the-case-file.
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join, relative, resolve } from "node:path";
import { parse } from "yaml";

export const EVALS = resolve(import.meta.dirname, "..");
export const REPO = resolve(EVALS, "..");
export const CASES = join(EVALS, "cases");

// caseFiles lists every case file under root, as paths relative to it ("conversational/draft-review.yaml").
export function caseFiles(root = CASES): string[] {
  return (readdirSync(root, { recursive: true }) as string[]).filter((f) => f.endsWith(".yaml")).sort();
}

// findCase resolves a case name — "draft-review" or "conversational/draft-review" — to its file under root.
export function findCase(name: string, root = CASES): string {
  const want = name.endsWith(".yaml") ? name : `${name}.yaml`;
  const hits = caseFiles(root).filter((f) => f === want || f.endsWith(`/${want}`));
  if (hits.length === 1) return join(root, hits[0]);
  if (!hits.length) throw new Error(`no case ${name} under ${relative(REPO, root) || root}`);
  throw new Error(`case ${name} is ambiguous: ${hits.join(", ")}; name its folder too`);
}

// Expect is a case's truth: the records that should come out, each with the relation (or any of the
// relations) it should come out with; the records that count neither way (doubtful); and the outcome.
export interface Expect {
  records: Record<string, string[]>;
  ignore: string[];
  outcome?: string;
}

export interface Case {
  id: string;
  // Free tags the report can be cut by: store, kind, half…
  tags: Record<string, string>;
  // What the flow is given: a draft, a task and its files, a question…
  input: Record<string, any>;
  expect: Expect;
}

// A variant runs the flow with its options, or (with of) recounts another variant's answers with one of
// the flow's named rescoring rules, opening no session.
export interface Variant {
  name: string;
  title: string;
  options: Record<string, any>;
  of?: string;
  rescore?: string;
}

export interface Benchmark {
  name: string;
  // file is the case's YAML file; group, the folder under cases/ it is in (the role it tests).
  file: string;
  group: string;
  // history is where its runs are recorded: evals/history/<group>/<name>/.
  history: string;
  description: string;
  // capability: a hill to climb, expected well under 100%; regression: expected near 100%.
  kind: "capability" | "regression";
  flow: string;
  // Fixture store → the component whose records are in scope.
  stores: Record<string, string>;
  trials: number;
  variants: Variant[];
  // The report's record columns: column title → the relations it counts.
  columns: Record<string, string[]>;
  // The outcomes the report counts, in order; empty when the flow has none.
  outcomes: string[];
  // Relations a returned outcome must rest on: an outcome is right only when one of the records the flow
  // returned with one of them is expected (any relation). Empty: the outcome alone decides.
  outcomeFrom: string[];
  cases: Case[];
}

function fail(file: string, why: string): never {
  throw new Error(`${file}: ${why}`);
}

const strings = (x: unknown): x is string[] => Array.isArray(x) && x.every((s) => typeof s === "string");

// locate finds a case file (findCase) and where its runs are recorded; root is evals/cases/ but in tests.
export function locate(caseName: string, root = CASES): { file: string; name: string; group: string; history: string } {
  const file = findCase(caseName, root);
  const group = relative(root, dirname(file));
  const name = file.slice(dirname(file).length + 1, -".yaml".length);
  const history = join(root === CASES ? join(EVALS, "history") : join(root, "..", "history"), group, name);
  return { file, name, group, history };
}

// load reads and checks a flow case file: one flow run over many cases (draft-review). Workflow cases, with
// steps, are read by workflow/case.ts.
export function load(caseName: string, root = CASES): Benchmark {
  const { file, name, group, history } = locate(caseName, root);
  let raw: any;
  try {
    raw = parse(readFileSync(file, "utf8"));
  } catch (e) {
    fail(file, `cannot be read: ${(e as Error).message}`);
  }
  if (!raw || typeof raw !== "object") fail(file, "is not a mapping");
  for (const k of ["description", "flow"]) if (typeof raw[k] !== "string" || !raw[k]) fail(file, `${k} must be a non-empty string`);
  const kind = raw.kind ?? "capability";
  if (kind !== "capability" && kind !== "regression") fail(file, "kind must be capability or regression");
  const trials = raw.trials ?? 1;
  if (!Number.isInteger(trials) || trials < 1) fail(file, "trials must be a whole number of at least 1");
  if (!raw.stores || typeof raw.stores !== "object") fail(file, "stores must map each fixture store to its component");

  const variants: Variant[] = (raw.variants ?? [{ name: "default" }]).map((v: any, i: number) => {
    if (typeof v?.name !== "string" || !v.name) fail(file, `variants[${i}] needs a name`);
    return { name: v.name, title: v.title ?? v.name, options: v.options ?? {}, of: v.of, rescore: v.rescore };
  });
  const names = new Set<string>();
  for (const v of variants) {
    if (names.has(v.name)) fail(file, `variant ${v.name} is declared twice`);
    names.add(v.name);
  }
  for (const v of variants) {
    if ((v.of === undefined) !== (v.rescore === undefined)) fail(file, `variant ${v.name}: of and rescore go together`);
    if (v.of !== undefined && !variants.some((w) => w.name === v.of && w.of === undefined)) fail(file, `variant ${v.name}: of names no variant that runs`);
  }

  const columns = raw.report?.columns ?? {};
  for (const [k, v] of Object.entries(columns)) if (!strings(v)) fail(file, `report.columns.${k} must list relations`);
  const outcomes = raw.report?.outcomes ?? [];
  if (!strings(outcomes)) fail(file, "report.outcomes must list outcomes");
  const outcomeFrom = raw.report?.outcome_from ?? [];
  if (!strings(outcomeFrom)) fail(file, "report.outcome_from must list relations");

  if (!Array.isArray(raw.cases) || !raw.cases.length) fail(file, "cases must be a non-empty list");
  const ids = new Set<string>();
  const cases: Case[] = raw.cases.map((c: any, i: number) => {
    const where = `cases[${i}]${c?.id ? ` (${c.id})` : ""}`;
    if (typeof c?.id !== "string" || !c.id) fail(file, `${where} needs an id`);
    if (ids.has(c.id)) fail(file, `case ${c.id} is declared twice`);
    ids.add(c.id);
    if (!c.input || typeof c.input !== "object") fail(file, `${where} needs an input`);
    const e = c.expect ?? {};
    const records: Record<string, string[]> = {};
    for (const [p, r] of Object.entries(e.records ?? {})) {
      const rel = typeof r === "string" ? [r] : r;
      if (!strings(rel) || !rel.length) fail(file, `${where}: expect.records.${p} must be a relation or a list of them`);
      records[p] = rel;
    }
    const ignore = e.ignore ?? [];
    if (!strings(ignore)) fail(file, `${where}: expect.ignore must list record paths`);
    if (e.outcome !== undefined && !outcomes.includes(e.outcome)) fail(file, `${where}: expect.outcome ${e.outcome} is not in report.outcomes`);
    if (outcomes.length && e.outcome === undefined) fail(file, `${where}: expect.outcome is missing`);
    return { id: c.id, tags: c.tags ?? {}, input: c.input, expect: { records, ignore, outcome: e.outcome } };
  });

  return {
    name, file, group, history, description: raw.description, kind, flow: raw.flow, stores: raw.stores, trials, variants,
    columns, outcomes, outcomeFrom, cases,
  };
}
