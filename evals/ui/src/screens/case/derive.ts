import type { CaseDetail, GridTrial, Outcome, Run, RunDetail } from '@/lib/api'

// What the Case screen computes from the API's answers: nothing here is invented, only counted.

export const shortModel = (m: string) => m.replace(/^claude-/, '')
export const describe = (c: { name: string; description: string }) => c.description.replace(new RegExp(`^${c.name}:\\s*`), '')

// A run's status, as the design system words it: every trial passed, some, none.
export function runStatus(r: Run): 'passed' | 'unstable' | 'failed' | 'skipped' {
  if (!r.trials) return 'skipped'
  if (r.trials_passed === r.trials) return 'passed'
  return r.trials_passed ? 'unstable' : 'failed'
}

// A check's outcome in one trial: passed, failed, the judge's unknown, or not reached (absent).
export type Cell = 'passed' | 'failed' | 'unknown' | 'not-reached'
export const cellOf = (o: Outcome | undefined): Cell => (!o ? 'not-reached' : o.pass === true ? 'passed' : o.pass === false ? 'failed' : 'unknown')

// The case's columns: each step with its checks, then the final checks under "end".
export type Column = { step: string; index: number; type: string; checks: { key: string; label: string; judged: boolean; weight: string }[] }
export function columns(c: CaseDetail): Column[] {
  const cols: Column[] = c.steps.map((s, i) => ({ step: s.id, index: i, type: s.type, checks: s.checks }))
  cols.push({ step: 'end', index: c.steps.length, type: 'end', checks: c.final })
  return cols
}

// Where a trial stopped: the key of the first must it failed, or why it ended.
export function stopOf(t: GridTrial): Outcome | null {
  if (t.pass) return null
  const failed = Object.values(t.cells).filter((o) => o.pass !== true)
  return failed.find((o) => o.weight === 'must' && o.pass === false) ?? failed[0] ?? null
}

// A step's state in a run: not reached by any trial, a trial stopped in it, or passed by every trial that ran it.
export function stepState(cols: Column[], col: Column, trials: GridTrial[]) {
  const isEnd = col.step === 'end'
  const nSteps = cols.length - 1
  const ran = trials.filter((t) => (isEnd ? t.reached >= nSteps : t.steps > col.index))
  const stopped = trials.filter((t) => !t.pass && (isEnd ? t.reached >= nSteps : t.steps === col.index + 1 && t.reached <= col.index))
  const state: 'passed' | 'failed' | 'not-reached' = !ran.length ? 'not-reached' : stopped.length ? 'failed' : 'passed'
  return { ran, stopped, state }
}

export const trialName = (t: { trial: number; example?: string; variant?: string }) => [`T${t.trial}`, t.example, t.variant].filter(Boolean).join(' · ')

// The time of a run, as the design shows it: the hour when the runs are of one day, else the day.
export function runLabel(runs: Run[], lang: string) {
  const days = new Set(runs.map((r) => r.date.slice(0, 10)))
  const time = new Intl.DateTimeFormat(lang, { hour: '2-digit', minute: '2-digit' })
  const day = new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'short' })
  return (r: Run) => (days.size <= 1 ? time.format(new Date(r.date)) : `${day.format(new Date(r.date))} ${time.format(new Date(r.date))}`)
}
export function dayRange(runs: Run[], lang: string) {
  if (!runs.length) return ''
  const day = new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'short' })
  const a = day.format(new Date(runs[0].date))
  const b = day.format(new Date(runs[runs.length - 1].date))
  return a === b ? a : `${a} – ${b}`
}

// pass@k of a run: its report's row when the run detail is loaded, else from its trials (any trial passed).
export function passAtK(r: Run, d?: RunDetail) {
  const cell = d?.rows[0] ? Object.entries(d.rows[0].cells).find(([k]) => k.startsWith('pass@')) : undefined
  if (cell && cell[1].of) return cell[1].got / cell[1].of
  return r.trials ? (r.trials_passed ? 1 : 0) : 0
}
export function passPowK(r: Run) {
  if (r.passk_of) return (r.passk_got ?? 0) / r.passk_of
  return r.trials ? (r.trials_passed === r.trials ? 1 : 0) : 0
}
