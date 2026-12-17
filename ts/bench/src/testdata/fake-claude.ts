// A stand-in for `claude -p --input-format stream-json --output-format stream-json`: for each user turn on
// stdin it prints a system line and a result line. The answers come from FAKE_ANSWERS (JSON array of
// strings, one per turn); an answer of "!error" is a result with is_error.
import { createInterface } from "node:readline";

const answers: string[] = JSON.parse(process.env.FAKE_ANSWERS ?? "[]");
let turn = 0;
for await (const line of createInterface({ input: process.stdin })) {
  const msg = JSON.parse(line);
  const text = answers[turn++] ?? "";
  process.stdout.write(JSON.stringify({ type: "system", echo: msg.message.content.slice(0, 40) }) + "\n");
  process.stdout.write("not json\n");
  if (text === "!error") {
    process.stdout.write(JSON.stringify({ type: "result", is_error: true, result: "usage limit" }) + "\n");
    continue;
  }
  process.stdout.write(JSON.stringify({ type: "result", result: text, usage: { input_tokens: 10, cache_creation_input_tokens: 5, cache_read_input_tokens: 100, output_tokens: 7 } }) + "\n");
}
