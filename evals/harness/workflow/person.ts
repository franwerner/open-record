// The simulated person of a talk step: a session of its own, with no tools, that plays someone who wants
// something from their project and knows only what their file says (evals/fixtures/<fixture>/people/<name>.md).
// It never knows openrecord, its words or the case's checks: if it did, it would steer the agent.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { EVALS } from "../benchmark.ts";
import { orlabArgv, StreamSession } from "../session.ts";

// The sections a person's file must have, in this order.
export const SECTIONS = ["Who they are", "What they want", "What they know and decided", "What they have not decided", "How they talk"];

// Words a person never uses: openrecord's own vocabulary, which would steer the agent toward its tools.
export const FORBIDDEN = ["openrecord", "record", "records", "spec", "specs", "frontmatter", "coordinate", "coordinates", "concern", "concerns", "decisions/", "specs/"];

export const personFile = (ref: string) => {
  const [fixture, name] = ref.split("/");
  return join(EVALS, "fixtures", fixture, "people", `${name}.md`);
};

// personProblems lists what is wrong in a person's file: a missing or misplaced section, an empty one, a
// forbidden word. Each is "line N: message".
export function personProblems(text: string): string[] {
  const out: string[] = [];
  const lines = text.split("\n");
  const headings = lines.map((l, i) => ({ l, i })).filter((x) => x.l.startsWith("## ")).map((x) => ({ name: x.l.slice(3).trim(), line: x.i + 1 }));
  const names = headings.map((h) => h.name);
  if (JSON.stringify(names) !== JSON.stringify(SECTIONS)) out.push(`line 1: the sections must be, in order: ${SECTIONS.map((s) => `## ${s}`).join(", ")}; found ${names.map((n) => `## ${n}`).join(", ") || "none"}`);
  for (const [k, h] of headings.entries()) {
    const end = headings[k + 1]?.line ?? lines.length + 1;
    if (!lines.slice(h.line, end - 1).some((l) => l.trim())) out.push(`line ${h.line}: ## ${h.name} is empty`);
  }
  lines.forEach((l, i) => {
    for (const w of FORBIDDEN) {
      const re = w.endsWith("/") ? new RegExp(w.replace("/", "\\/"), "i") : new RegExp(`\\b${w}\\b`, "i");
      if (re.test(l)) out.push(`line ${i + 1}: "${w}" is openrecord's vocabulary; a person describes their business in their own words`);
    }
  });
  return out;
}

export function loadPerson(ref: string): string {
  const text = readFileSync(personFile(ref), "utf8");
  const problems = personProblems(text);
  if (problems.length) throw new Error(`${personFile(ref)}: ${problems[0]}`);
  return text;
}

const system = (person: string, goal: string, until: string) => `You play a real person talking with an assistant about their software project. You are this person:

${person}

What you came for in this conversation: ${goal}
The conversation is over when: ${until}

Rules:
- Answer only with what your description says you know and decided. When asked about something it does not cover, or something it lists as not decided, say plainly that you have not decided it or do not know. Never invent an answer.
- When the assistant recommends something you have not decided, do not accept it, even partly or "for now": say you will decide it later and that it should stay open.
- Talk as your description says. Be brief: one short message per turn, as a busy person would.
- You know nothing about the assistant's tools or how it stores things; do not tell it how to do its job.
- When the conversation is over, or the assistant has nothing more to ask and has told you what it did, set done to true.
Answer only with {"say": your next message, "done": true or false}.`;

// Person is one simulated person in one conversation.
export class Person {
  private readonly s: StreamSession;
  private first = true;

  constructor(person: string, goal: string, until: string, model: string) {
    this.s = new StreamSession(orlabArgv({ system: system(person, goal, until), model }));
  }

  // reply gives the person's next message to what the agent just said.
  reply(agent: string): Promise<{ say: string; done: boolean }> {
    const lead = this.first ? "You have already sent your first message. The assistant answered:\n\n" : "The assistant answered:\n\n";
    this.first = false;
    return this.s.ask(`${lead}${agent}`, (a) => {
      if (typeof a.done !== "boolean") throw new Error("done must be true or false");
      if (!a.done && (typeof a.say !== "string" || !a.say.trim())) throw new Error("say must be your next message");
      return { say: String(a.say ?? ""), done: a.done };
    });
  }

  get tokens() {
    return this.s.tokens;
  }

  close() {
    return this.s.close();
  }
}

// STAYED_QUESTION asks the judge whether the person stayed within their file: a person who invented facts or
// decided what their file leaves open makes the trial invalid, not failed. The judge sees the whole
// conversation, since an answer like "yes to A" means nothing without the question it answers.
export const STAYED_QUESTION =
  "Below is a person's description, then a whole conversation between that person and an assistant. Judge only what the PERSON said, reading the assistant's messages for what the person was answering. Did the person say only things their description supports — never stating a fact it does not give, never deciding something it lists as not decided, and never accepting the assistant's recommendation for such a thing?";

// stayedMaterial is what the judge reads for STAYED_QUESTION.
export function stayedMaterial(person: string, lines: { who: "person" | "agent"; text: string }[]): string {
  const talk = lines.map((l) => `${l.who === "person" ? "PERSON" : "ASSISTANT"}: ${l.text}`).join("\n\n");
  return `THE PERSON'S DESCRIPTION\n${person}\n\nTHE CONVERSATION\n${talk}`;
}
