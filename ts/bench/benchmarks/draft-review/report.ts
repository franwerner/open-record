// The run's table, in the shape of task 33's (implementar/datos-33/mediciones.md): per variant, how many of
// the records the truth names the reviewer found, how many drafts it settled right as already covered, an
// edit or new, how many records it returned that the truth does not name, and how many clashes it found.
import type { Cell, Result, Summary } from "../../src/summary.ts";
import { cell } from "../../src/summary.ts";
import { type Answer, CASES, type Counts, ROWS, score, table } from "./score.ts";

const COLUMNS: [string, (n: Counts) => Cell][] = [
  ["finds the record", (n) => ({ got: n["home found"], of: n["home of"] })],
  ["already covered", (n) => ({ got: n["right covered"], of: n["of covered"] })],
  ["edit", (n) => ({ got: n["right edit"], of: n["of edit"] })],
  ["new", (n) => ({ got: n["right new"], of: n["of new"] })],
  ["extra", (n) => ({ got: n.extra })],
  ["clashes", (n) => ({ got: n["clash found"], of: n["clash of"] })],
];

const mean = (xs: number[]) => (xs.length ? Math.round(xs.reduce((a, b) => a + b, 0) / xs.length) : 0);

export function answers(results: Result[]): Answer[] {
  return results.map((r) => {
    const id = String(r.vars.case);
    const base = { id, variant: r.provider, run: r.repeat + 1, tok: (r.metadata?.tok ?? [0, 0, 0]) as Answer["tok"], sec: r.metadata?.sec ?? 0 };
    if (r.error || !r.output) return { ...base, scope: 0, picked: [], found: {}, error: r.error ?? "no output" };
    return { ...base, ...JSON.parse(r.output) };
  });
}

export function summarize(results: Result[]): Summary {
  const xs = answers(results);
  const t = table(xs);
  const rows = ROWS.map((row) => ({
    label: row.label,
    cells: Object.fromEntries(COLUMNS.map(([name, f]) => [name, f(t.get(row.label)!)])),
  }));
  const stats: Record<string, Record<string, number>> = {};
  for (const v of new Set(xs.map((x) => x.variant))) {
    const ok = xs.filter((x) => x.variant === v && !x.error);
    stats[v] = {
      answers: ok.length,
      "scope": mean(ok.map((x) => x.scope)),
      "read in full": mean(ok.map((x) => x.picked.length)),
      "sec": mean(ok.map((x) => x.sec)),
      "max sec": Math.max(0, ...ok.map((x) => x.sec)),
      "new tokens": mean(ok.map((x) => x.tok[0])),
      "cached tokens": mean(ok.map((x) => x.tok[1])),
      "output tokens": mean(ok.map((x) => x.tok[2])),
    };
  }
  const errors = xs.filter((x) => x.error).length;
  const head = `| | ${COLUMNS.map(([n]) => n).join(" | ")} |\n| --- |${COLUMNS.map(() => " --- |").join("")}\n`;
  const body = ROWS.map((row, i) => `| ${row.title} | ${COLUMNS.map(([n]) => cell(rows[i].cells[n])).join(" | ")} |`).join("\n");
  const per = Object.entries(stats)
    .map(([v, s]) => `- ${v}: ${s.answers} answers, ${s.sec} s per draft (max ${s["max sec"]}), ${s["new tokens"]} new tokens, ${s["read in full"]} of ${s.scope} records read in full`)
    .join("\n");
  const f = (label: string) => rows.find((r) => r.label === label)!.cells;
  const headline = ROWS.map((r) => `${r.label}: ${cell(f(r.label)["finds the record"])} found, ${f(r.label)["new"].got}/${f(r.label)["new"].of} new, ${f(r.label)["extra"].got} extra`).join("; ");
  return {
    headline: headline + (errors ? `; ${errors} errors` : ""),
    table: `${xs.length - errors} answers over ${CASES.length} drafts${errors ? `, ${errors} errors` : ""}.\n\n${head}${body}\n\n${per}\n`,
    rows,
    errors,
    stats,
    perTest: xs.map((x) => {
      if (x.error) return { case: x.id, variant: x.variant, run: x.run, error: x.error };
      const s = score(x);
      return { case: x.id, variant: x.variant, run: x.run, want: s.want, got: s.got, missed: s.missed, extra: s.extra, sec: x.sec, tok: x.tok };
    }),
  };
}

export default summarize;
