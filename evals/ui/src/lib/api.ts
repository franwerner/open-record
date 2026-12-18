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

export type TrendPoint = { id: number; date: string; rate: number | null; status: Exclude<Status, 'never'>; cost_usd: number | null }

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

// Running a case: POST /api/cases/{role}/{name}/run with a RunRequest (JSON) starts a job; its progress streams
// from GET /api/jobs/{id}/events as server-sent events: `progress` (one of ProgressEvent), `log` (a JSON
// string), `end` (the Job). POST /api/jobs/{id}/stop stops it, and nothing is stored.
export type RunRequest = {
  trials?: number
  concurrency?: number
  filter?: string
  model?: string
  effort?: 'low' | 'medium' | 'high' | 'xhigh' | 'max'
  record?: boolean // default true; false keeps the run only
  refresh?: boolean // default true; false skips reinstalling openrecord for orlab
}
export type Job = {
  id: number
  case: string
  args: string[]
  started: string
  state: 'running' | 'done' | 'failed' | 'stopped'
  run: number | null // the run it stored
  events?: ProgressEvent[]
  log?: string[]
  exit_code: number | null
}
export type ProgressEvent =
  | { event: 'start'; case: string; trials: number; concurrency: number; steps: number }
  | { event: 'trial-start' | 'step'; trial: number; example: string; variant: string; step?: string }
  | {
      event: 'trial'
      trial: number
      example: string
      variant: string
      pass: boolean
      reached: number
      steps: number
      sec: number
      tok: [number, number, number]
      error: string
      invalid: string
    }
  | { event: 'stored'; run: number; recorded: boolean }

async function post<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error ?? res.statusText)
  return data as T
}

export const startRun = (role: string, name: string, q: RunRequest) => post<Job>(`/api/cases/${role}/${name}/run`, q)
export const stopJob = (id: number) => post<Job>(`/api/jobs/${id}/stop`, {})
export const fetchJobs = () => get<{ jobs: Job[] }>('/api/jobs').then((b) => b.jobs)
export const jobEvents = (id: number) => new EventSource(`/api/jobs/${id}/events`)

// Editing: case files (cases/<role>/<name>.yaml) and people's files (fixtures/<fixture>/people/<name>.md), by
// their path under evals/. A save names the hash of the version it read (base); eval lint must accept the text,
// or nothing is written (422 with its problems). The UI never commits.
export type LintProblem = { line: number; message: string }
export type EvalsFile = { path: string; content?: string; hash: string }
export type Changed = { path: string; status: string } // a path under the repository, git status's code

export const fetchFiles = () => get<{ files: EvalsFile[] }>('/api/files').then((b) => b.files)
export const fetchFile = (path: string) => get<EvalsFile>(`/api/file?path=${encodeURIComponent(path)}`)
export const lintFile = (path: string, content: string) =>
  post<{ problems: LintProblem[] }>('/api/file/lint', { path, content }).then((b) => b.problems)
export const saveFile = (path: string, content: string, base: string) => post<EvalsFile>('/api/file/save', { path, content, base })
export const copyCase = (from: string, path: string) => post<EvalsFile>('/api/file/copy', { from, path })
export const fetchChanged = () => get<{ changed: Changed[] }>('/api/git/status').then((b) => b.changed)
export const fetchDiff = (path: string) =>
  get<{ path: string; status: string; diff: string }>(`/api/git/diff?path=${encodeURIComponent(path)}`)

// Reviewing the judge: GET /api/judge/queue?case=&limit= (unknown first, then a stable sample of yes and no, not
// yet reviewed), POST /api/judge/review, GET /api/judge/agreement (per question, most disagreements first).
export type JudgeItem = {
  run: number
  trial: number // index in the run's trials, as /api/runs/{id}/trials/{n}
  key: string
  call: number
  benchmark: string
  date: string
  step: string
  label: string
  question: string
  question_from: 'run' | 'case' | 'label'
  material?: string
  material_kept: boolean
  verdict: 'yes' | 'no' | 'unknown'
  why: string
  model?: string
}
export type Mark = 'agree' | 'disagree' | 'unsure'
export type Agreement = {
  benchmark: string
  key: string
  question: string
  answers: number
  unknown: number
  agree: number
  disagree: number
  unsure: number
  rate: number | null
}

export const fetchJudgeQueue = (benchmark = '', limit = 50) =>
  get<{ items: JudgeItem[]; counts: Record<string, number> }>(`/api/judge/queue?case=${encodeURIComponent(benchmark)}&limit=${limit}`)
export const reviewJudge = (item: JudgeItem, mark: Mark, note = '') =>
  post('/api/judge/review', { run: item.run, trial: item.trial, key: item.key, call: item.call, mark, note })
export const fetchAgreement = () => get<{ questions: Agreement[] }>('/api/judge/agreement').then((b) => b.questions)
