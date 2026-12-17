// The judge: a separate session with no tools that answers one question about one piece of material — a
// record, an answer — with yes, no or unknown, and why. Unknown never passes.
import { orlabArgv, StreamSession } from "../session.ts";

export type Verdict = "yes" | "no" | "unknown";

const SYSTEM =
  "You check one statement about a piece of material from a software project. Answer only from the material. If it does not let you decide, answer unknown. Answer only with the JSON asked for.";

export async function judge(question: string, material: string, model: string): Promise<{ verdict: Verdict; why: string }> {
  const s = new StreamSession(orlabArgv({ system: SYSTEM, model }));
  try {
    return await s.ask(
      `QUESTION\n${question}\n\nMATERIAL\n${material}\n\nAnswer {"verdict":"yes"|"no"|"unknown","why": at most 30 words}.`,
      (a) => {
        if (!["yes", "no", "unknown"].includes(a.verdict)) throw new Error("verdict must be yes, no or unknown");
        return { verdict: a.verdict as Verdict, why: String(a.why ?? "") };
      },
    );
  } finally {
    await s.close();
  }
}
