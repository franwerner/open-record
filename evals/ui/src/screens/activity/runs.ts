import type { CaseRow, Run } from '@/lib/api'

// The runs of one case, recorded and kept only, oldest first: GET /api/cases/{role}/{name}/runs.
// No route lists every run across cases, so the Activity screen asks this one per case and merges them.
export async function fetchCaseRuns(role: string, name: string): Promise<Run[]> {
  const res = await fetch(`/api/cases/${role}/${name}/runs`)
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
  return ((await res.json()) as { runs: Run[] }).runs
}

export const caseRunsKey = (c: Pick<CaseRow, 'role' | 'name'>) => ['case-runs', c.role, c.name] as const

// A run's result as the design system names it, from its trials (or its pass^k when it kept no trial counts).
export type RunResult = { passed: number | null; total: number | null; status: 'passed' | 'failed' | 'unstable' | 'unknown' }
export function resultOf(r: Run): RunResult {
  const total = r.trials ?? r.passk_of
  const passed = r.trials != null ? r.trials_passed : r.passk_got
  if (!total || passed == null) return { passed: null, total: null, status: 'unknown' }
  return { passed, total, status: passed === total ? 'passed' : passed === 0 ? 'failed' : 'unstable' }
}
