// A fixture's records, read from its sources in the repository (evals/fixtures/<store>/records/), and the text
// blocks sessions are shown of them.
import { readFileSync, readdirSync } from "node:fs";
import { join, resolve } from "node:path";

const FIXTURES = resolve(import.meta.dirname, "..", "fixtures");

export interface Rec {
  path: string;
  title: string;
  description: string;
  body: string;
}

export interface Draft {
  title: string;
  description: string;
  body: string;
}

const loaded = new Map<string, Map<string, Rec>>();

// load returns every record of one component of a fixture store — its decisions, and the specs naming it —
// by path, in path order.
export function load(store: string, component: string): Map<string, Rec> {
  const key = `${store}/${component}`;
  const hit = loaded.get(key);
  if (hit) return hit;
  const base = join(FIXTURES, store, "records");
  const files = (readdirSync(base, { recursive: true }) as string[]).filter((f) => f.endsWith(".md")).sort();
  const out = new Map<string, Rec>();
  for (const p of files) {
    const text = readFileSync(join(base, p), "utf8");
    const cut = text.indexOf("\n---\n");
    const head = text.slice(0, cut);
    const body = text.slice(cut + 5);
    const field = (k: string) => new RegExp(`^${k}: (.*)$`, "m").exec(head)?.[1] ?? "";
    if (p.startsWith("decisions/") && p.split("/")[1] !== component) continue;
    if (p.startsWith("specs/") && !field("components").split(/\s+/).includes(component)) continue;
    out.set(p, { path: p, title: field("title"), description: field("description"), body: body.trim() });
  }
  loaded.set(key, out);
  return out;
}

// group is the folder a record is filed in: decisions/<component>/<concern>, or specs/<type>.
export function group(p: string): string {
  return p.split("/").slice(0, p.startsWith("decisions/") ? 3 : 2).join("/");
}

export const lines = (rs: Rec[]) => rs.map((r, i) => `${i + 1}. ${r.path} | ${r.title} | ${r.description}\n`).join("");
export const full = (rs: Rec[]) => rs.map((r, i) => `\n===== ${i + 1}. ${r.path}\n${r.title}\n${r.description}\n\n${r.body}\n`).join("");
export const draft = (d: Draft) => `Title: ${d.title}\nDescription: ${d.description}\n\n${d.body}\n`;
