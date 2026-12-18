import type { EvalsFile, LintProblem } from '@/lib/api'

// A save's outcome as the Files screen needs it: @/lib/api's saveFile throws on any refusal and drops the
// status and the problems, which the screen shows. POST /api/file/save answers 422 with eval lint's problems
// (nothing written) and 409 when the file changed since it was read.
export type SaveOutcome =
  | { kind: 'saved'; file: EvalsFile }
  | { kind: 'refused'; message: string; problems: LintProblem[] }
  | { kind: 'conflict'; message: string }
  | { kind: 'error'; message: string }

export async function saveChecked(path: string, content: string, base: string): Promise<SaveOutcome> {
  let res: Response
  try {
    res = await fetch('/api/file/save', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ path, content, base }) })
  } catch (e) {
    return { kind: 'error', message: (e as Error).message }
  }
  const body = await res.json().catch(() => ({ error: res.statusText }))
  if (res.ok) return { kind: 'saved', file: body as EvalsFile }
  if (res.status === 422) return { kind: 'refused', message: body.error ?? '', problems: body.problems ?? [] }
  if (res.status === 409) return { kind: 'conflict', message: body.error ?? '' }
  return { kind: 'error', message: body.error ?? res.statusText }
}

// A unified diff as InlineDiff's lines: added and removed lines numbered in the new file (removed ones in the
// old), context and hunk headers as context lines; the git headers before the first hunk are left out.
export type DiffLine = { type: 'add' | 'del' | 'ctx'; n?: number; text: string }
export function diffLines(diff: string): DiffLine[] {
  const out: DiffLine[] = []
  let oldN = 0
  let newN = 0
  let inHunk = false
  for (const line of diff.split('\n')) {
    const h = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$/.exec(line)
    if (h) {
      inHunk = true
      oldN = Number(h[1])
      newN = Number(h[2])
      out.push({ type: 'ctx', text: line })
      continue
    }
    if (!inHunk || line.startsWith('\\')) continue
    if (line.startsWith('+')) out.push({ type: 'add', n: newN++, text: line.slice(1) })
    else if (line.startsWith('-')) out.push({ type: 'del', n: oldN++, text: line.slice(1) })
    else if (line.startsWith(' ')) {
      out.push({ type: 'ctx', n: newN, text: line.slice(1) })
      oldN++
      newN++
    }
  }
  return out
}
