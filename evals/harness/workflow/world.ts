// The world a workflow case starts from: a fixture built once per run as a project, then copied into orlab's
// home for each trial, so every trial starts clean and none sees another's changes.
import { execFileSync } from "node:child_process";
import { chmodSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { EVALS } from "../benchmark.ts";
import { quote } from "../session.ts";
import { asOrlab, inProject } from "./orlab.ts";

export interface World {
  // dir holds project/, the built fixture, readable by orlab.
  dir: string;
  fixture: string;
}

// buildWorld builds the fixture with evals/harness/fixture.py into a temporary directory any user can read
// (orlab copies from it), as e2e-ai/lab/refresh.sh stages its binary.
export function buildWorld(fixture: string): World {
  const dir = mkdtempSync(join(tmpdir(), "openrecord-evals-world-"));
  chmodSync(dir, 0o755);
  execFileSync("python3", [join(EVALS, "harness", "fixture.py"), "build", fixture, "--into", join(dir, "project")], { stdio: ["ignore", "ignore", "pipe"] });
  execFileSync("chmod", ["-R", "a+rX", dir]);
  return { dir, fixture };
}

export function dropWorld(w: World): void {
  rmSync(w.dir, { recursive: true, force: true });
}

// placeTrial copies the world into orlab's home at ~/evals/<run>/<label>/project, deploys openrecord's skills
// into it (`openrecord deploy .claude`, as e2e-ai/run.sh does) and commits everything, so what the trial
// changes is what git reports. It returns the project's absolute path.
export async function placeTrial(w: World, run: string, label: string): Promise<string> {
  const rel = `evals/${run}/${label}`;
  const r = await asOrlab(
    `set -e; mkdir -p ~/${rel} && cp -r ${quote(join(w.dir, "project"))} ~/${rel}/project && cd ~/${rel}/project && ` +
      `openrecord deploy .claude >/dev/null && git add -A && git -c user.name=orlab -c user.email=orlab@local commit -qm world && pwd`,
  );
  if (r.code !== 0) throw new Error(`could not place the world for ${label}: ${(r.stderr || r.stdout).slice(0, 400)}`);
  return r.stdout.trim().split("\n").at(-1)!;
}

// changedFiles lists the project's files that differ from the world, by path relative to the project.
export async function changedFiles(project: string): Promise<string[]> {
  const r = await asOrlab(inProject(project, "git status --porcelain --untracked-files=all"));
  if (r.code !== 0) throw new Error(`git status failed in ${project}: ${r.stderr}`);
  return r.stdout
    .split("\n")
    .filter(Boolean)
    .map((l) => l.slice(3).split(" -> ").at(-1)!.replace(/^"|"$/g, ""));
}

// newFiles lists the project's files that did not exist in the world, by path relative to the project.
export async function newFiles(project: string): Promise<string[]> {
  const r = await asOrlab(inProject(project, "git status --porcelain --untracked-files=all"));
  if (r.code !== 0) throw new Error(`git status failed in ${project}: ${r.stderr}`);
  return r.stdout
    .split("\n")
    .filter((l) => l.startsWith("?? ") || l.startsWith("A "))
    .map((l) => l.slice(3).replace(/^"|"$/g, ""));
}
