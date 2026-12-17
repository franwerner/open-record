// One trial of a workflow case: place the world, run the steps in order with their checks, then the final
// checks. A must that does not pass ends the workflow at that step: later steps would measure nothing.
import { type Check, labelOf, type WorkflowCase } from "./case.ts";
import { say } from "./agent.ts";
import { type Context, evaluate, type Outcome } from "./aspects.ts";
import { placeTrial, type World } from "./world.ts";

export interface StepResult {
  id: string;
  answer: string;
  error?: string;
  sec: number;
  outcomes: Outcome[];
}

export interface WorkflowTrial {
  case: string;
  trial: number;
  project?: string;
  // reached: how many steps ran to the end with every must passed.
  reached: number;
  steps: StepResult[];
  final: Outcome[];
  pass: boolean;
  // score: the checks that passed, over every check of the case (those never reached count as not passed).
  score: number;
  error?: string;
  sec: number;
  tok: [number, number, number];
  events: any[][];
}

// The checks every case gets unless it sets defaults: false.
export const DEFAULTS: Check[] = [
  { weight: "must", aspect: "store", props: { valid: true }, label: labelOf("store", { valid: true }), key: "default.valid" },
  { weight: "must", aspect: "store", props: { no_hand_edits: true }, label: labelOf("store", { no_hand_edits: true }), key: "default.no_hand_edits" },
];

export const finalChecks = (c: WorkflowCase) => [...c.expect, ...(c.defaults ? DEFAULTS : [])];

export const totalChecks = (c: WorkflowCase) => c.steps.reduce((n, s) => n + s.expect.length, 0) + finalChecks(c).length;

const blocks = (outcomes: Outcome[]) => outcomes.some((o) => o.weight === "must" && o.pass !== true);

export async function runWorkflowTrial(c: WorkflowCase, world: World, run: string, trial: number): Promise<WorkflowTrial> {
  const t0 = Date.now();
  const out: WorkflowTrial = { case: c.name, trial, reached: 0, steps: [], final: [], pass: false, score: 0, sec: 0, tok: [0, 0, 0], events: [] };
  const finish = () => {
    const all = [...out.steps.flatMap((s) => s.outcomes), ...out.final];
    out.score = all.filter((o) => o.pass === true).length / Math.max(1, totalChecks(c));
    out.sec = Math.round((Date.now() - t0) / 1000);
    return out;
  };
  try {
    out.project = await placeTrial(world, run, `${c.name}-${trial}`);
  } catch (e) {
    out.error = (e as Error).message;
    return finish();
  }
  let session: string | undefined;
  for (const step of c.steps) {
    const said = await say(out.project, step.say, session);
    session = said.sessionId ?? session;
    out.events.push(said.events);
    for (let i = 0; i < 3; i++) out.tok[i] += said.tok[i];
    const result: StepResult = { id: step.id, answer: said.answer, error: said.error, sec: said.sec, outcomes: [] };
    out.steps.push(result);
    if (said.error) {
      out.error = `step ${step.id}: ${said.error}`;
      return finish();
    }
    const ctx: Context = { project: out.project, step: step.id, events: said.events, answer: said.answer, judgeModel: c.judgeModel };
    for (const check of step.expect) result.outcomes.push(await evaluate(check, ctx));
    if (blocks(result.outcomes)) return finish();
    out.reached++;
  }
  const ctx: Context = { project: out.project, step: "end", events: out.events.flat(), answer: out.steps.at(-1)?.answer ?? "", judgeModel: c.judgeModel };
  for (const check of finalChecks(c)) out.final.push(await evaluate(check, ctx));
  out.pass = !blocks(out.final) && out.reached === c.steps.length;
  return finish();
}
