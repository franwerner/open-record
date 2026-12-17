// eval lint: what is wrongly written in evals/ is refused before any session opens. For each case file it
// checks the format (the same loaders the runner uses), that everything it names exists — the fixture, the
// records and files of its checks —, and, for a flow case file, that every case passes with its own truth.
// Each problem is printed as `file:line: message`; the exit code is 1 when there is any.
//
//   node harness/lint.ts            every case file under evals/cases/, and every simulated person's file
//   node harness/lint.ts FILE...    only these files (the project hook passes the file just edited): case files, or people/*.md
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join, relative, resolve } from "node:path";
import { LineCounter, parseDocument } from "yaml";
import { CASES, caseFiles, EVALS, load, locate, REPO } from "./benchmark.ts";
import { grade } from "./grade.ts";
import { isWorkflow, loadWorkflow } from "./workflow/case.ts";
import { personFile, personProblems } from "./workflow/person.ts";

export interface Problem {
  file: string;
  line: number;
  message: string;
}

// lineOf finds the line of the YAML node a loader message points at ("steps[0].expect[1]", "cases[3]"), or 1.
function lineOf(text: string, message: string): number {
  const counter = new LineCounter();
  const doc = parseDocument(text, { lineCounter: counter });
  const path: (string | number)[] = [];
  const m = /(steps|cases)\[(\d+)\](?:\.expect\[(\d+)\])?/.exec(message);
  if (m) {
    path.push(m[1], Number(m[2]));
    if (m[3] !== undefined) path.push("expect", Number(m[3]));
  } else if (/: expect\[(\d+)\]/.test(message)) {
    path.push("expect", Number(/: expect\[(\d+)\]/.exec(message)![1]));
  } else {
    const key = /unknown key (\w+)|^[^:]*: (\w+) must|(\w+)\.fixture/.exec(message.replace(/^.*?\.yaml: /, ""));
    const k = key?.[1] ?? key?.[2] ?? key?.[3];
    if (k) path.push(k);
  }
  const node: any = path.length ? doc.getIn(path, true) : undefined;
  const at = node?.range?.[0] ?? (path.length ? (doc.contents as any)?.items?.find((p: any) => p.key?.value === path[0])?.key?.range?.[0] : undefined);
  return at === undefined ? 1 : counter.linePos(at).line;
}

const recordsOf = (fixture: string) => join(EVALS, "fixtures", fixture, "records");

export function lintFile(file: string, root = CASES): Problem[] {
  const out: Problem[] = [];
  const rel = relative(REPO, file);
  const text = readFileSync(file, "utf8");
  const add = (message: string, line?: number) => out.push({ file: rel, line: line ?? lineOf(text, message), message: message.replace(`${file}: `, "").replace(`${file}`, "") });
  let where: ReturnType<typeof locate>;
  try {
    where = locate(relative(root, file), root);
  } catch (e) {
    add((e as Error).message, 1);
    return out;
  }
  try {
    if (isWorkflow(file)) {
      const c = loadWorkflow(file, where);
      if (c.person && !existsSync(personFile(c.person))) add(`person: no ${relative(REPO, personFile(c.person))}`, lineOf(text, "person must"));
      const records = recordsOf(c.world.fixture);
      if (!existsSync(records)) add(`world.fixture: no fixture ${c.world.fixture} in evals/fixtures/`, lineOf(text, "world.fixture"));
      const checks = [...c.steps.flatMap((s, i) => s.expect.map((x, j) => ({ x, at: `steps[${i}].expect[${j}]` }))), ...c.expect.map((x, j) => ({ x, at: `: expect[${j}]` }))];
      for (const { x, at } of checks) {
        const named: string[] = [];
        if (x.aspect === "record" && typeof x.props.path === "string" && x.props.exists !== false) named.push(x.props.path);
        if (x.aspect === "files") for (const f of [...(x.props.only_changed ?? []), ...(x.props.unchanged ?? [])]) if (f.startsWith(".openrecord/")) named.push(f.slice(".openrecord/".length));
        for (const p of named) if (existsSync(records) && !existsSync(join(records, p))) add(`${at}: ${p} is not a record of fixture ${c.world.fixture}`, lineOf(text, at));
      }
    } else {
      const b = load(relative(root, file), root);
      for (const store of Object.keys(b.stores)) if (!existsSync(recordsOf(store))) add(`stores: no fixture ${store} in evals/fixtures/`, lineOf(text, "stores must"));
      b.cases.forEach((c, i) => {
        const store = c.input.store ?? Object.keys(b.stores)[0];
        const records = recordsOf(store);
        for (const p of [...Object.keys(c.expect.records), ...c.expect.ignore]) {
          if (existsSync(records) && !existsSync(join(records, p))) add(`cases[${i}] (${c.id}): ${p} is not a record of fixture ${store}`, lineOf(text, `cases[${i}]`));
        }
        const answer = { records: Object.fromEntries(Object.entries(c.expect.records).map(([p, r]) => [p, { relation: r[0] }])), outcome: c.expect.outcome };
        if (!grade(answer, c, b).pass) add(`cases[${i}] (${c.id}): its own truth, given as the answer, does not pass: the case is ambiguous`, lineOf(text, `cases[${i}]`));
      });
    }
  } catch (e) {
    add((e as Error).message);
  }
  return out;
}

// lintPerson checks a simulated person's file (evals/fixtures/<fixture>/people/<name>.md).
export function lintPerson(file: string): Problem[] {
  return personProblems(readFileSync(file, "utf8")).map((p) => {
    const m = /^line (\d+): (.*)$/.exec(p)!;
    return { file: relative(REPO, file), line: Number(m[1]), message: m[2] };
  });
}

const peopleFiles = () =>
  (readdirSync(join(EVALS, "fixtures"), { recursive: true }) as string[]).filter((f) => /(^|\/)people\/[^/]+\.md$/.test(f)).map((f) => join(EVALS, "fixtures", f));

export function lint(files?: string[]): Problem[] {
  const all = files?.length ? files.map((f) => resolve(f)) : [...caseFiles().map((f) => join(CASES, f)), ...peopleFiles()];
  return all.flatMap((f) => (f.endsWith(".md") ? lintPerson(f) : lintFile(f)));
}

if (import.meta.main) {
  const files = process.argv.slice(2);
  const problems = lint(files);
  for (const p of problems) process.stderr.write(`${p.file}:${p.line}: ${p.message}\n`);
  const n = files.length || caseFiles().length + peopleFiles().length;
  if (problems.length) {
    process.stderr.write(`eval lint: ${problems.length} problem(s) in ${n} file(s)\n`);
    process.exit(1);
  }
  process.stdout.write(`eval lint: ${n} file(s), no problem\n`);
}
