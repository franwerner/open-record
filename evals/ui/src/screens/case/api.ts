import type { EvalsFile, LintProblem } from '@/lib/api'

// What the Case screen needs from the API beyond src/lib/api.ts.

// A save's three answers: written, refused by eval lint (422, its problems), or the file changed since it was read
// (409). saveFile in src/lib/api.ts throws on both refusals and loses the problems, so the form calls this.
export type SaveResult =
  | { ok: true; file: EvalsFile }
  | { ok: false; status: 422; problems: LintProblem[]; error: string }
  | { ok: false; status: number; problems: LintProblem[]; error: string }

export async function saveCaseFile(path: string, content: string, base: string): Promise<SaveResult> {
  const res = await fetch('/api/file/save', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path, content, base }),
  })
  const body = await res.json().catch(() => ({}))
  if (res.ok) return { ok: true, file: body as EvalsFile }
  return { ok: false, status: res.status, problems: (body.problems as LintProblem[]) ?? [], error: body.error ?? res.statusText }
}
