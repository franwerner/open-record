import type { Lang } from '@/app/prefs'
import type { Outcome, TrialDetail } from '@/lib/api'

// What GET /api/runs/{id}/trials/{n} gives beyond src/lib/api.ts's types: a judged outcome keeps the judge's
// calls (`judged`), each with its question, the material it read, its verdict, its reason and its model.
export type JudgeCall = { question: string; material: string; verdict: 'yes' | 'no' | 'unknown'; why: string; model?: string }
export type JudgedOutcome = Outcome & { judged?: JudgeCall[] }
export type TrialWithJudged = Omit<TrialDetail, 'steps' | 'final'> & {
  steps: (Omit<TrialDetail['steps'][number], 'outcomes'> & { outcomes: JudgedOutcome[] })[]
  final: JudgedOutcome[]
}

// Numbers, money and dates in the person's language.
export const num = (n: number, lang: Lang) => new Intl.NumberFormat(lang).format(n)
export const usd = (n: number | null | undefined, lang: Lang) =>
  n == null ? '—' : new Intl.NumberFormat(lang, { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(n)
export const when = (iso: string, lang: Lang) =>
  new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
export const pct = (f: number, lang: Lang) => new Intl.NumberFormat(lang, { style: 'percent', maximumFractionDigits: 0 }).format(f)

// Keys typed into a field are the field's, never a screen's shortcut.
export const typing = (e: KeyboardEvent) => {
  const el = e.target as HTMLElement | null
  return !!el && (el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName))
}
export const reducedMotion = () => !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
