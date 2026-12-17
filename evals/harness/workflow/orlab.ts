// Commands run as the lab user orlab, in a login shell: the only way evals touch a project under test.
import { execFile } from "node:child_process";
import { execFileSync } from "node:child_process";
import { quote } from "../session.ts";

export interface Ran {
  code: number;
  stdout: string;
  stderr: string;
}

// asOrlab runs cmd with bash -lc as orlab; input, when given, is its stdin. It never throws on a non-zero exit.
export function asOrlab(cmd: string, input?: string, timeoutMs = 15 * 60 * 1000): Promise<Ran> {
  return new Promise((resolve) => {
    const p = execFile("sudo", ["-n", "-iu", "orlab", "bash", "-lc", cmd], { maxBuffer: 256 << 20, timeout: timeoutMs }, (err, stdout, stderr) => {
      const code = err ? (typeof (err as any).code === "number" ? (err as any).code : 1) : 0;
      resolve({ code, stdout: String(stdout), stderr: String(stderr) || (err && !stdout ? err.message : "") });
    });
    if (input !== undefined) p.stdin?.end(input);
    else p.stdin?.end();
  });
}

let home: string | undefined;

// orlabHome is orlab's home directory.
export function orlabHome(): string {
  home ??= execFileSync("getent", ["passwd", "orlab"], { encoding: "utf8" }).split(":")[5];
  return home;
}

// inProject is a command run from inside a project of orlab's.
export const inProject = (project: string, cmd: string) => `cd ${quote(project)} && ${cmd}`;
