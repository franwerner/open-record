import { useEffect, useState } from 'react'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import type { CaseDetail, RunRequest } from '@/lib/api'
import { shortModel } from './derive'
import type { JobView, LiveTrial } from './useJob'
import { words } from './words'

const EFFORTS = ['low', 'medium', 'high', 'xhigh', 'max'] as const
const TONES = ['salvia', 'marea', 'arena', 'lavanda', 'niebla', 'musgo', 'vino', 'tinta']

// The run panel: what to run (trials, concurrency, model, effort, record or keep only) and the job, live.
export function RunPanel({ detail, view, onStart, onStop, onHide }: { detail: CaseDetail; view: JobView; onStart: (r: RunRequest) => void; onStop: () => void; onHide: () => void }) {
  const t = useT(words)
  const { lang } = usePrefs()
  const [trials, setTrials] = useState('')
  const [conc, setConc] = useState('')
  const [model, setModel] = useState('')
  const [effort, setEffort] = useState('')
  const [keep, setKeep] = useState('record')
  const [now, setNow] = useState(Date.now())
  const job = view.job
  const running = job?.state === 'running'
  useEffect(() => {
    if (!running) return
    const id = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(id)
  }, [running])

  const models = [...new Set([detail.agent_model, ...detail.runs.flatMap((r) => [r.agent_model, ...r.models])].filter(Boolean))]
  const n = new Intl.NumberFormat(lang, { style: 'unit', unit: 'second' })
  const start = () => {
    const req: RunRequest = { record: keep === 'record' }
    const k = Number.parseInt(trials, 10)
    if (k > 0) req.trials = k
    const c = Number.parseInt(conc, 10)
    if (c > 0) req.concurrency = c
    if (model) req.model = model
    if (effort) req.effort = effort as RunRequest['effort']
    onStart(req)
  }
  const stepIndex = (id?: string) => (id ? detail.steps.findIndex((s) => s.id === id) : -1)
  const rowOf = (tr: LiveTrial, i: number) => {
    const r = tr.result
    const tone = TONES[i % TONES.length]
    const nSteps = view.steps || detail.steps.length
    if (r) {
      const at = detail.steps[Math.max(0, r.steps - 1)]?.id ?? ''
      const bad = r.error || r.invalid
      return {
        tone, state: r.pass ? 'idle' : 'stuck', progress: nSteps ? r.reached / nSteps : 1,
        label: r.pass ? t.pTrialPassed(tr.trial) : t.pTrialStopped(tr.trial, at),
        sub: bad || t.pReached(r.reached, r.steps), failed: !r.pass, secs: r.sec,
      }
    }
    if (job && job.state !== 'running') return { tone, state: 'stuck', progress: 0.5, label: t.pTrialCut(tr.trial), sub: t.pYouStopped, failed: false, secs: Math.round((now - tr.startedAt) / 1000) }
    const si = stepIndex(tr.step)
    return {
      tone, state: si >= 0 ? 'working' : 'reading', progress: nSteps && si >= 0 ? (si + 0.5) / nSteps : 0.1,
      label: si >= 0 ? t.pStep(tr.trial, si + 1, nSteps, tr.step ?? '') : t.pTrialRunning(tr.trial),
      sub: [tr.example, tr.variant].filter(Boolean).join(' · '), failed: false, secs: Math.round((now - tr.startedAt) / 1000),
    }
  }
  const results = view.trials.filter((x) => x.result)
  const passed = results.filter((x) => x.result?.pass).length
  const doneStatus = job?.state === 'stopped' ? 'skipped' : job?.state === 'failed' ? 'failed' : passed === results.length && results.length ? 'passed' : passed ? 'unstable' : 'failed'
  const badge = job?.state === 'stopped' ? t.pBadge.stopped : job?.state === 'failed' ? t.pBadge.failed : t.ofN(passed, results.length)
  const doneText =
    job?.state === 'stopped' ? t.pStoppedText
      : job?.state === 'failed' ? t.pFailedText(String(job.exit_code ?? t.none))
        : view.stored ? (view.stored.recorded ? t.pDoneRecorded : t.pDoneKept) : t.pDoneNotStored
  const elapsed = job ? Math.max(0, Math.round(((running ? now : Date.now()) - Date.parse(job.started)) / 1000)) : 0
  const total = view.total || view.trials.length

  return (
    <>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, minmax(0, 1fr))', gap: 'var(--space-3)' }}>
        <or.Input label={t.pTrials} mono value={trials} onChange={(e: { target: { value: string } }) => setTrials(e.target.value)} type="number" placeholder={t.pFromCase} hint={t.pTrialsHint} />
        <or.Input label={t.pConc} mono value={conc} onChange={(e: { target: { value: string } }) => setConc(e.target.value)} type="number" placeholder={t.pFromCase} />
        <or.Select label={t.pModel} mono value={model} onChange={(e: { target: { value: string } }) => setModel(e.target.value)}
          options={[{ value: '', label: t.pFromCaseValue(shortModel(detail.agent_model) || t.none) }, ...models.map((m) => ({ value: m, label: shortModel(m) }))]} />
        <or.Select label={t.pEffort} value={effort} onChange={(e: { target: { value: string } }) => setEffort(e.target.value)}
          options={[{ value: '', label: t.pFromCaseValue(detail.agent_effort || t.pClaudeDefault) }, ...EFFORTS.map((x) => ({ value: x, label: x }))]} />
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <span className="label">{t.pKeep}</span>
        <or.ToggleGroup label={t.pKeep} options={[{ value: 'record', label: t.keepRecord }, { value: 'keep', label: t.keepOnly }]} value={keep} onChange={setKeep} />
        <span className="caption" style={{ color: 'var(--ink-faint)' }}>{t.pKeepNote}</span>
      </div>
      {view.error && <span className="body-sm" style={{ color: 'var(--status-failed)' }}>{t.pStartFailed}{view.error}</span>}
      {job && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', paddingTop: 'var(--space-3)', borderTop: '1px solid var(--line)' }} aria-live="polite">
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{running ? t.pLive : t.pFinished}</span>
            <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{n.format(elapsed)}</span>
          </div>
          {view.trials.length === 0 && running && <span className="body-sm" style={{ color: 'var(--ink-muted)' }}>{t.pStarting}</span>}
          {view.trials.map((tr, i) => {
            const r = rowOf(tr, i)
            return (
              <div key={`${tr.trial}|${tr.example}|${tr.variant}`} style={{ display: 'grid', gridTemplateColumns: '52px minmax(0, 1fr) 48px', alignItems: 'center', gap: 'var(--space-3)', minHeight: 44 }}>
                <or.Pointer tone={r.tone} state={r.state} progress={r.progress} size={20} />
                <span style={{ display: 'flex', flexDirection: 'column', minWidth: 0 }}>
                  <span className="or-mono-sm">{r.label}</span>
                  <span className="or-mono-xs" style={{ color: r.failed ? 'var(--status-failed)' : 'var(--ink-faint)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }} title={r.sub}>{r.sub}</span>
                </span>
                <span className="or-mono-xs" style={{ textAlign: 'right', color: 'var(--ink-muted)' }}>{n.format(r.secs)}</span>
              </div>
            )
          })}
          {!running && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)', padding: 'var(--space-3)', borderRadius: 'var(--radius-md)', background: 'var(--surface-hover)' }}>
              <or.StatusBadge status={doneStatus} label={badge} />
              <span className="body-sm" style={{ color: 'var(--ink-muted)' }}>{doneText}</span>
            </div>
          )}
          {job.state === 'failed' && view.log.length > 0 && <or.CodeBlock title={t.pLog} language="sh" code={view.log.slice(-12).join('\n')} lineNumbers={false} />}
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 'var(--space-2)', paddingTop: 'var(--space-4)', marginTop: 'auto', borderTop: '1px solid var(--line)' }}>
        <or.Button variant="ghost" onClick={onHide}>{t.pHide}</or.Button>
        {!running && <or.Button variant="primary" icon="play" onClick={start}>{job ? t.pAgain : t.pStart}</or.Button>}
        {running && <or.Button variant="danger" icon="stop" onClick={onStop}>{total ? t.pStop(Math.max(1, total - results.length)) : t.pStopAll}</or.Button>}
      </div>
    </>
  )
}
