// One trial of a workflow case: place the world, run the steps in order with their checks, then the final
// checks. A must that does not pass ends the workflow at that step: later steps would measure nothing.
import { type Check, labelOf, type WorkflowCase } from "./case.ts";
import { type Said, say } from "./agent.ts";
import { type Context, evaluate, type Outcome } from "./aspects.ts";
import { judge } from "./judge.ts";
import { loadPerson, Person, STAYED_QUESTION, stayedMaterial } from "./person.ts";
import { placeTrial, type World } from "./world.ts";

// A line of a talk step's conversation.
export interface Line {
  who: "person" | "agent";
  text: string;
}

export interface StepResult {
  id: string;
  answer: string;
  error?: string;
  sec: number;
  outcomes: Outcome[];
  // talk steps: the conversation, and how it ended — the person was done, or max_turns ran out.
  conversation?: Line[];
  ended?: "done" | "max_turns";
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
  // invalid: the simulated person said something its file does not support; the trial measures nothing
  // about the agent and counts neither way.
  invalid?: string;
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
  const turn = async (text: string): Promise<Said> => {
    const said = await say(out.project!, text, session);
    session = said.sessionId ?? session;
    out.events.push(said.events);
    for (let i = 0; i < 3; i++) out.tok[i] += said.tok[i];
    return said;
  };
  for (const step of c.steps) {
    const t0 = Date.now();
    const from = out.events.length;
    let said = await turn(step.say);
    const result: StepResult = { id: step.id, answer: said.answer, error: said.error, sec: 0, outcomes: [] };
    out.steps.push(result);
    if (step.type === "talk" && !said.error) {
      const personText = loadPerson(c.person!);
      const person = new Person(personText, step.say, step.until!, c.judgeModel);
      const lines: Line[] = [{ who: "person", text: step.say }];
      result.ended = "max_turns";
      try {
        for (let n = 0; n < step.maxTurns! && !said.error; n++) {
          lines.push({ who: "agent", text: said.answer });
          const r = await person.reply(said.answer);
          if (r.done) {
            result.ended = "done";
            break;
          }
          lines.push({ who: "person", text: r.say });
          said = await turn(r.say);
        }
      } finally {
        for (let i = 0; i < 3; i++) out.tok[i] += person.tokens[i];
        await person.close();
      }
      result.conversation = lines;
      result.answer = said.answer;
      result.error = said.error;
      if (!said.error) {
        const j = await judge(STAYED_QUESTION, stayedMaterial(personText, lines), c.judgeModel);
        if (j.verdict !== "yes") {
          out.invalid = `step ${step.id}: the simulated person did not stay within its file (${j.verdict}: ${j.why})`;
          result.sec = Math.round((Date.now() - t0) / 1000);
          return finish();
        }
      }
    }
    result.sec = Math.round((Date.now() - t0) / 1000);
    if (result.error) {
      out.error = `step ${step.id}: ${result.error}`;
      return finish();
    }
    const ctx: Context = { project: out.project, step: step.id, events: out.events.slice(from).flat(), answer: result.answer, conversation: result.conversation, judgeModel: c.judgeModel };
    for (const check of step.expect) result.outcomes.push(await evaluate(check, ctx));
    if (blocks(result.outcomes)) return finish();
    out.reached++;
  }
  const ctx: Context = { project: out.project, step: "end", events: out.events.flat(), answer: out.steps.at(-1)?.answer ?? "", conversation: out.steps.flatMap((s) => s.conversation ?? []), judgeModel: c.judgeModel };
  for (const check of finalChecks(c)) out.final.push(await evaluate(check, ctx));
  out.pass = !blocks(out.final) && out.reached === c.steps.length;
  return finish();
}
