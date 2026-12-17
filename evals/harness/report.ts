// The report every benchmark gets, from its answers: per variant, the expected records found per column,
// the outcomes settled right, the extra records, and how often a case passes — per trial, in at least one
// of k trials (pass@k) and in all k (pass^k).
import type { Benchmark } from "./benchmark.ts";
import type { Answer } from "./flows/flow.ts";
import { flow } from "./flows/index.ts";
import { grade } from "./grade.ts";
import { cell, type Cell, type Summary } from "./summary.ts";

// A trial: one answer of one variant to one case, or the error that stopped it.
export interface Trial {
  variant: string;
  case: string;
  trial: number;
  answer?: Answer;
  error?: string;
  sec?: number;
  tok?: [number, number, number];
}

const mean = (xs: number[]) => (xs.length ? Math.round(xs.reduce((a, b) => a + b, 0) / xs.length) : 0);

// expand adds the trials of the variants that recount another one's answers.
export function expand(b: Benchmark, trials: Trial[]): Trial[] {
  const out = [...trials];
  const f = flow(b.flow);
  for (const v of b.variants.filter((x) => x.of)) {
    const rule = f.rescore?.[v.rescore!];
    if (!rule) throw new Error(`variant ${v.name}: flow ${b.flow} has no rescore rule ${v.rescore}`);
    for (const t of trials.filter((x) => x.variant === v.of)) {
      const c = b.cases.find((x) => x.id === t.case)!;
      out.push({ ...t, variant: v.name, answer: t.answer && rule(t.answer, c, b) });
    }
  }
  return out;
}

export function summarize(b: Benchmark, raw: Trial[]): Summary {
  const trials = expand(b, raw);
  const byId = new Map(b.cases.map((c) => [c.id, c]));
  const rows: Summary["rows"] = [];
  const stats: Record<string, Record<string, number>> = {};
  const perTest: unknown[] = [];
  let errors = 0;
  for (const v of b.variants) {
    const mine = trials.filter((t) => t.variant === v.name);
    const cells: Record<string, Cell> = {};
    for (const title of Object.keys(b.columns)) cells[title] = { got: 0, of: 0 };
    for (const o of b.outcomes) cells[o] = { got: 0, of: 0 };
    cells.extra = { got: 0 };
    const passes = new Map<string, boolean[]>();
    for (const t of mine) {
      if (!t.answer) {
        if (!v.of) errors++;
        perTest.push({ variant: v.name, case: t.case, trial: t.trial, error: t.error });
        continue;
      }
      const c = byId.get(t.case);
      if (!c) throw new Error(`an answer names case ${t.case}, which the benchmark does not have`);
      const g = grade(t.answer, c, b);
      for (const [title, n] of Object.entries(g.found)) {
        cells[title].got += n.got;
        cells[title].of! += n.of;
      }
      if (g.outcome) {
        cells[g.outcome.want].of! += 1;
        cells[g.outcome.want].got += g.outcome.right ? 1 : 0;
      }
      cells.extra.got += g.extra.length;
      passes.set(t.case, [...(passes.get(t.case) ?? []), g.pass]);
      perTest.push({ variant: v.name, case: t.case, trial: t.trial, pass: g.pass, score: Math.round(g.score * 100) / 100, outcome: g.outcome, missed: g.missed, extra: g.extra, sec: t.sec, tok: t.tok });
    }
    const all = [...passes.values()];
    cells["pass per trial"] = { got: all.flat().filter(Boolean).length, of: all.flat().length };
    cells["pass@k"] = { got: all.filter((p) => p.some(Boolean)).length, of: all.length };
    cells["pass^k"] = { got: all.filter((p) => p.every(Boolean)).length, of: all.length };
    rows.push({ label: v.name, cells });
    if (!v.of) {
      const ok = mine.filter((t) => t.answer);
      const metaKeys = [...new Set(ok.flatMap((t) => Object.keys(t.answer!.meta ?? {})))];
      stats[v.name] = {
        answers: ok.length,
        sec: mean(ok.map((t) => t.sec ?? 0)),
        "max sec": Math.max(0, ...ok.map((t) => t.sec ?? 0)),
        "new tokens": mean(ok.map((t) => t.tok?.[0] ?? 0)),
        "cached tokens": mean(ok.map((t) => t.tok?.[1] ?? 0)),
        "output tokens": mean(ok.map((t) => t.tok?.[2] ?? 0)),
        ...Object.fromEntries(metaKeys.map((k) => [k, mean(ok.map((t) => t.answer!.meta?.[k] ?? 0))])),
      };
    }
  }
  const names = Object.keys(rows[0]?.cells ?? {});
  const titles = new Map(b.variants.map((v) => [v.name, v.title]));
  const k = Math.max(1, ...raw.map((t) => t.trial));
  const table =
    `${b.description.trim()}\n\n${new Set(raw.map((t) => t.case)).size} of ${b.cases.length} cases, ${k} trial(s) each; ${raw.length - errors} answers${errors ? `, ${errors} errors` : ""}.\n\n` +
    `| | ${names.map((n) => (n.startsWith("pass") && n !== "pass per trial" ? n.replace("k", String(k)) : n)).join(" | ")} |\n| --- |${names.map(() => " --- |").join("")}\n` +
    rows.map((r) => `| ${titles.get(r.label)} | ${names.map((n) => cell(r.cells[n])).join(" | ")} |`).join("\n") +
    "\n\n" +
    Object.entries(stats).map(([v, s]) => `- ${v}: ${Object.entries(s).map(([key, n]) => `${key} ${n}`).join(", ")}`).join("\n") +
    "\n";
  const first = Object.keys(b.columns)[0];
  const headline = rows
    .map((r) => `${r.label}: ${first ? `${cell(r.cells[first])} ${first}, ` : ""}pass^${k} ${cell(r.cells["pass^k"])}, ${r.cells.extra.got} extra`)
    .join("; ");
  return { headline: headline + (errors ? `; ${errors} errors` : ""), table, rows, errors, stats, perTest };
}
