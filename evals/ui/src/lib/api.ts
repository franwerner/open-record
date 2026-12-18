// The JSON API of `eval ui` (evals/harness/server/server.go).

export type Status = 'passing' | 'unstable' | 'failing' | 'never'

export type Run = {
  id: number
  benchmark: string
  date: string
  recorded: boolean
  version: string
  commit: string
  dirty: boolean
  headline: string
  fingerprint: string
  trials_passed: number | null
  trials: number | null
  passk_got: number | null
  passk_of: number | null
  k: number | null
  cost_usd: number | null
  raw_path: string
}

export type TrendPoint = { id: number; date: string; rate: number | null }

export type CaseRow = {
  role: string
  name: string
  description: string
  kind: string
  error?: string
  status: Status
  runs: number
  last: Run | null
  trend: TrendPoint[]
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path)
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
  return res.json() as Promise<T>
}

export const fetchCases = () => get<{ cases: CaseRow[] }>('/api/cases').then((b) => b.cases)
