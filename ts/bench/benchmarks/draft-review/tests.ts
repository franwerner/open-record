// One promptfoo test per draft of data/cases.json; the variants are the providers of promptfooconfig.yaml.
import { CASES } from "./score.ts";

export default function tests() {
  return CASES.map((c) => ({
    description: `${c.id} ${c.store} ${c.kind} ${c.half} ${c.type}`,
    vars: { case: c.id },
  }));
}
