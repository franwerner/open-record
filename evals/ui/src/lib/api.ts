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
  // The model the agent ran with; its effort ("" is Claude Code's default, null when the run did not keep it);
  // every model its transcripts report.
  agent_model: string
  agent_effort: string | null
  models: string[]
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

// The Case screen: GET /api/cases/{role}/{name}.
export type CheckDef = { key: string; weight: 'must' | 'score'; label: string; judged: boolean }
export type StepDef = { id: string; type: 'say' | 'talk' | 'ask' | 'change'; say?: string; ask?: string; checks: CheckDef[] }
export type CaseDetail = {
  role: string
  name: string
  description: string
  kind: string
  error?: string
  agent_model: string // empty when the case opens no agent session (ask steps only)
  agent_effort: string
  judge_model: string
  fixture: string
  person: string
  steps: StepDef[]
  final: CheckDef[]
  runs: Run[]
}

// A check's result in one trial. pass null: the judge answered unknown. at: the tool calls that decided it.
export type Outcome = {
  key: string
  step: string
  weight: 'must' | 'score'
  label: string
  pass: boolean | null
  why: string
  how: 'code' | 'judged'
  at?: string[]
}

// GET /api/runs/{id}: a cell absent from a trial's cells was not reached.
export type GridCheck = { key: string; step: string; weight: string; label: string; passed: number; of: number }
export type GridTrial = {
  index: number
  trial: number
  example?: string
  variant?: string
  pass: boolean
  reached: number
  steps: number
  score: number
  sec: number
  tok: [number, number, number]
  invalid?: string
  error?: string
  cells: Record<string, Outcome>
}
export type RunDetail = {
  run: Run
  rows: { label: string; cells: Record<string, { got: number; of?: number }> }[]
  table: string
  grid: { checks: GridCheck[]; trials: GridTrial[] } | null
  problem?: string
}

// GET /api/runs/{a}/compare/{b}
export type Comparison = {
  before: Run
  after: Run
  warnings: string[]
  checks: { key: string; step: string; weight: string; label: string; before: GridCheck | null; after: GridCheck | null; changed: boolean }[]
  text?: string
}

// GET /api/runs/{id}/trials/{n}: the n-th trial (0-based), its transcript split by step.
export type Item =
  | { kind: 'person' | 'agent'; text: string }
  | { kind: 'tool'; id: string; tool: string; summary: string; input: Record<string, unknown>; result?: string; is_error?: boolean }
export type TrialDetail = {
  run: Run
  index: number
  of: number
  trial: number
  example?: string
  variant?: string
  pass: boolean
  reached: number
  score: number
  sec: number
  tok: [number, number, number]
  cost_usd: number | null
  invalid?: string
  error?: string
  steps: { id: string; type: string; sec: number; error?: string; ended?: string; answer: string; items: Item[]; outcomes: Outcome[] }[]
  final: Outcome[]
}

export const fetchCase = (role: string, name: string) => get<CaseDetail>(`/api/cases/${role}/${name}`)
export const fetchRun = (id: number) => get<RunDetail>(`/api/runs/${id}`)
export const fetchComparison = (before: number, after: number) => get<Comparison>(`/api/runs/${before}/compare/${after}`)
export const fetchTrial = (run: number, index: number) => get<TrialDetail>(`/api/runs/${run}/trials/${index}`)
