import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link } from 'react-router'
import { usePrefs } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import type { Messages } from '@/i18n/es'
import { type Job, jobEvents, type ProgressEvent, stopJob } from '@/lib/api'
import { int } from './format'

type Trial = { who: string; steps: number; step: string; done: boolean }

// What a job's progress events say so far: how many trials, how many steps each, where every trial is.
function follow(events: ProgressEvent[]) {
  let total = 0
  let steps = 0
  const trials = new Map<string, Trial>()
  const key = (e: { trial: number; example: string; variant: string }) => `${e.example}|${e.variant}|${e.trial}`
  const who = (e: { trial: number; example: string; variant: string }) => [e.example, e.variant, `T${e.trial}`].filter(Boolean).join(' ')
  for (const e of events) {
    if (e.event === 'start') {
      total = e.trials
      steps = e.steps
    } else if (e.event === 'trial-start') {
      trials.set(key(e), { who: who(e), steps: 0, step: '', done: false })
    } else if (e.event === 'step') {
      const t = trials.get(key(e)) ?? { who: who(e), steps: 0, step: '', done: false }
      trials.set(key(e), { ...t, steps: t.steps + 1, step: e.step ?? '' })
    } else if (e.event === 'trial') {
      const t = trials.get(key(e)) ?? { who: who(e), steps: 0, step: '', done: false }
      trials.set(key(e), { ...t, done: true })
    }
  }
  const list = [...trials.values()]
  return { total, steps, running: list.filter((t) => !t.done), done: list.filter((t) => t.done).length }
}

// LiveJob is one running job, followed live from its server-sent events, with a button that stops it.
export function LiveJob({ job, t }: { job: Job; t: Messages['activity'] }) {
  const { lang } = usePrefs()
  const qc = useQueryClient()
  const [events, setEvents] = useState<ProgressEvent[]>(job.events ?? [])
  const [now, setNow] = useState(Date.now())
  const [stopping, setStopping] = useState(false)
  const [stopError, setStopError] = useState('')

  useEffect(() => {
    const es = jobEvents(job.id)
    // The server sends every event so far on each connection, so a reconnection starts over.
    es.onopen = () => setEvents([])
    es.addEventListener('progress', (m) => setEvents((prev) => [...prev, JSON.parse((m as MessageEvent).data) as ProgressEvent]))
    es.addEventListener('end', () => {
      es.close()
      void qc.invalidateQueries({ queryKey: ['jobs'] })
      void qc.invalidateQueries({ queryKey: ['cases'] })
      void qc.invalidateQueries({ queryKey: ['case-runs'] })
    })
    return () => es.close()
  }, [job.id, qc])

  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(id)
  }, [])

  const f = follow(events)
  const secs = Math.max(0, Math.round((now - Date.parse(job.started)) / 1000))
  const parts = f.running.map((r) => t.trialStep(r.who, Math.max(1, r.steps), f.steps, r.step || '…'))
  const text = [...(parts.length ? parts : [t.waiting]), t.secs(int(lang, secs))].join('  ·  ')
  const [role, name] = job.case.split('/')

  const stop = async () => {
    setStopping(true)
    setStopError('')
    try {
      await stopJob(job.id)
      void qc.invalidateQueries({ queryKey: ['jobs'] })
    } catch (e) {
      setStopError((e as Error).message)
      setStopping(false)
    }
  }

  return (
    <div className="orc-live">
      <div style={{ display: 'flex', gap: 'var(--space-3)' }}>
        <or.Pointer tone="salvia" state="working" progress={f.total ? f.done / f.total : 0} size={24} />
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 4, minWidth: 0 }}>
        <Link to={`/cases/${role}/${name}`} data-cur="open" className="or-mono" style={{ fontWeight: 500, color: 'var(--ink)', textDecoration: 'none' }}>
          {job.case}
        </Link>
        <span className="or-mono-xs or-shimmer" style={{ color: 'var(--ink-muted)' }}>{text}</span>
        {f.total > 0 && <span className="or-mono-xs" aria-live="polite" style={{ color: 'var(--ink-faint)' }}>{t.trialsDone(f.done, f.total)}</span>}
        {stopError && <span className="or-mono-xs" role="alert" style={{ color: 'var(--status-failed)' }}>{t.stopFailed}{stopError}</span>}
      </div>
      <or.Button variant="danger" icon="stop" onClick={stop} disabled={stopping}>{stopping ? t.stopping : t.stop}</or.Button>
    </div>
  )
}
