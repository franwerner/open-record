// `openrecord impact --for-review` as the lab user orlab, in a project of orlab's home: the reviewer session
// as the product opens it today. It needs the binary installed for orlab (e2e-ai/lab/refresh.sh).
import { execFile } from "node:child_process";
import { quote } from "./session.ts";

export interface ImpactReviewInput {
  // project is a directory in orlab's home, relative to it or absolute, holding a store.
  project: string;
  files: string[];
  context: string;
}

export function impactReviewArgv(i: ImpactReviewInput): string[] {
  const cmd = ["openrecord impact --files", ...i.files.map(quote), "--for-review --context", quote(i.context)].join(" ");
  return ["sudo", "-n", "-iu", "orlab", "bash", "-lc", `cd ${quote(i.project)} && exec ${cmd}`];
}

// impactReview returns the command's JSON output, parsed, and how long it took in seconds.
export function impactReview(i: ImpactReviewInput, argv = impactReviewArgv(i)): Promise<{ output: any; sec: number }> {
  const t0 = Date.now();
  return new Promise((resolve, reject) => {
    execFile(argv[0], argv.slice(1), { maxBuffer: 64 << 20, timeout: 12 * 60 * 1000 }, (err, stdout, stderr) => {
      if (err) return reject(new Error(`impact --for-review failed: ${String(stdout || stderr || err.message).slice(0, 500)}`));
      try {
        resolve({ output: JSON.parse(stdout), sec: Math.round((Date.now() - t0) / 1000) });
      } catch {
        reject(new Error("impact --for-review printed no JSON: " + stdout.slice(0, 300)));
      }
    });
  });
}
