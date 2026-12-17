// The report of a workflow case: how often it passes (per trial, pass@k, pass^k), how far it gets, and each
// check — which step, must or score, decided by code or by the judge — with how many trials it passed in.
import { cell, type Cell, type Summary } from "../summary.ts";
import { finalChecks, type WorkflowTrial } from "./trial.ts";
import type { WorkflowCase } from "./case.ts";

const mean = (xs: number[]) => (xs.length ? Math.round(xs.reduce((a, b) => a + b, 0) / xs.length) : 0);

export function summarizeWorkflow(c: WorkflowCase, all: WorkflowTrial[]): Summary {
  // A trial whose simulated person left its file measures nothing about the agent: it counts neither way.
  const invalid = all.filter((t) => t.invalid);
  const trials = all.filter((t) => !t.invalid);
  const errors = trials.filter((t) => t.error).length;
  const k = trials.length;
  const caseCells: Record<string, Cell> = {
    "pass per trial": { got: trials.filter((t) => t.pass).length, of: k },
    [`pass@${k}`]: { got: trials.some((t) => t.pass) ? 1 : 0, of: 1 },
    [`pass^${k}`]: { got: k > 0 && trials.every((t) => t.pass) ? 1 : 0, of: 1 },
    "steps reached": { got: trials.reduce((n, t) => n + t.reached, 0), of: k * c.steps.length },
  };
  const rows: Summary["rows"] = [{ label: "case", cells: caseCells }];
  const checks = [...c.steps.flatMap((s) => s.expect.map((x) => ({ step: s.id, check: x }))), ...finalChecks(c).map((x) => ({ step: "end", check: x }))];
  const lines: string[] = [];
  for (const { check } of checks) {
    const outs = trials.flatMap((t) => [...t.steps.flatMap((s) => s.outcomes), ...t.final]).filter((o) => o.key === check.key);
    const passed = outs.filter((o) => o.pass === true).length;
    const unknown = outs.filter((o) => o.pass === null).length;
    const how = outs[0]?.how ?? (check.props.judge ? "judged" : "code");
    rows.push({ label: `${check.key} · ${check.weight} · ${check.label}`, cells: { passed: { got: passed, of: k }, unknown: { got: unknown } } });
    lines.push(`| ${check.key} | ${check.weight} | ${how} | ${check.label.replaceAll("|", "\\|")} | ${passed} of ${k} | ${unknown} | ${outs.length < k ? `not reached in ${k - outs.length}` : ""} |`);
  }
  const talks = trials.flatMap((t) => t.steps.filter((s) => s.conversation).map((s) => `- trial ${t.trial}, ${s.id}: ${s.conversation!.length} messages, ended ${s.ended === "done" ? "by the person" : "at max_turns"}`));
  const failures = trials.flatMap((t) =>
    [t.error ? `- trial ${t.trial}: error: ${t.error.slice(0, 200)}` : "", ...[...t.steps.flatMap((s) => s.outcomes), ...t.final].filter((o) => o.pass !== true).map((o) => `- trial ${t.trial}, ${o.step}, ${o.label}: ${o.pass === null ? "unknown" : "failed"} — ${o.why.slice(0, 200)}`)].filter(Boolean),
  );
  const table =
    `${c.description.trim()}\n\n${k} trial(s); ${cell(caseCells["pass per trial"])} passed; ${cell(caseCells["steps reached"])} steps reached` +
    `${errors ? `; ${errors} errors` : ""}${invalid.length ? `; ${invalid.length} invalid` : ""}; ${mean(trials.map((t) => t.sec))} s and ${mean(trials.map((t) => t.tok[0]))} new tokens per trial.\n\n` +
    "| Check | Weight | How | What | Passed | Unknown | |\n| --- | --- | --- | --- | --- | --- | --- |\n" +
    lines.join("\n") +
    (talks.length ? `\n\nConversations:\n\n${talks.join("\n")}` : "") +
    (failures.length ? `\n\nWhat did not pass:\n\n${failures.join("\n")}` : "") +
    (invalid.length ? `\n\nInvalid trials, counted neither way:\n\n${invalid.map((t) => `- trial ${t.trial}: ${t.invalid}`).join("\n")}` : "") +
    `\n\nProjects, transcripts included: ${all.map((t) => t.project ?? "-").join(", ")}\n`;
  return {
    headline: `pass ${cell(caseCells["pass per trial"])}, pass^${k} ${cell(caseCells[`pass^${k}`])}, steps ${cell(caseCells["steps reached"])}${errors ? `, ${errors} errors` : ""}`,
    table,
    rows,
    errors,
    stats: { trials: { sec: mean(trials.map((t) => t.sec)), "new tokens": mean(trials.map((t) => t.tok[0])), "cached tokens": mean(trials.map((t) => t.tok[1])), "output tokens": mean(trials.map((t) => t.tok[2])) } },
    perTest: all.map((t) => ({
      invalid: t.invalid,
      trial: t.trial,
      pass: t.pass,
      reached: t.reached,
      score: Math.round(t.score * 100) / 100,
      error: t.error,
      project: t.project,
      outcomes: [...t.steps.flatMap((s) => s.outcomes), ...t.final],
    })),
  };
}
