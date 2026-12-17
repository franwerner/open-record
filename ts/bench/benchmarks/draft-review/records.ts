// The fixture records a draft is compared with, read from the fixture sources in the repository
// (fixtures/<store>/records/), and the text blocks the sessions are shown.
import { readFileSync, readdirSync } from "node:fs";
import { join, resolve } from "node:path";

export const ROOT = resolve(import.meta.dirname, "../../../..");

// The component each fixture's drafts are about: its decisions, and the specs naming it.
export const MAIN: Record<string, string> = { shop: "shopfront", medicore: "hospital-backend" };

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

// load returns every record of the store's main component, by path, in path order.
export function load(store: string): Map<string, Rec> {
  const hit = loaded.get(store);
  if (hit) return hit;
  const base = join(ROOT, "fixtures", store, "records");
  const files = (readdirSync(base, { recursive: true }) as string[]).filter((f) => f.endsWith(".md")).sort();
  const out = new Map<string, Rec>();
  for (const p of files) {
    const text = readFileSync(join(base, p), "utf8");
    const cut = text.indexOf("\n---\n");
    const head = text.slice(0, cut);
    const body = text.slice(cut + 5);
    const field = (k: string) => new RegExp(`^${k}: (.*)$`, "m").exec(head)?.[1] ?? "";
    if (p.startsWith("decisions/") && p.split("/")[1] !== MAIN[store]) continue;
    if (p.startsWith("specs/") && !field("components").split(/\s+/).includes(MAIN[store])) continue;
    out.set(p, { path: p, title: field("title"), description: field("description"), body: body.trim() });
  }
  loaded.set(store, out);
  return out;
}

// group is the folder a record is filed in: decisions/<component>/<concern>, or specs/<type>.
export function group(p: string): string {
  return p.split("/").slice(0, p.startsWith("decisions/") ? 3 : 2).join("/");
}

export const lines = (rs: Rec[]) => rs.map((r, i) => `${i + 1}. ${r.path} | ${r.title} | ${r.description}\n`).join("");
export const full = (rs: Rec[]) => rs.map((r, i) => `\n===== ${i + 1}. ${r.path}\n${r.title}\n${r.description}\n\n${r.body}\n`).join("");
export const draft = (d: Draft) => `Title: ${d.title}\nDescription: ${d.description}\n\n${d.body}\n`;
