import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState } from 'react'
import { type Job, jobEvents, type ProgressEvent, type RunRequest, startRun, stopJob } from '@/lib/api'

// A trial of a job, as its progress events tell it.
export type LiveTrial = {
  trial: number
  example: string
  variant: string
  step?: string // the step it is on
  startedAt: number // when this page heard it start (ms)
  result?: Extract<ProgressEvent, { event: 'trial' }>
}

export type JobView = {
  job: Job | null
  total: number // trials announced by the start event
  steps: number
  trials: LiveTrial[]
  stored: { run: number; recorded: boolean } | null
  log: string[]
  error: string
}

const empty: JobView = { job: null, total: 0, steps: 0, trials: [], stored: null, log: [], error: '' }
const keyOf = (e: { trial: number; example: string; variant: string }) => `${e.trial}|${e.example}|${e.variant}`

// useJob follows one job of a case live: started from here, or found running when the screen opens. It applies
// every progress event (the stream replays them all on connecting), keeps the last lines of the runner's log, and
// once the job ends refetches the case and the case list, so a stored run shows at once.
export function useJob(role: string, name: string, running: Job | undefined) {
  const qc = useQueryClient()
  const [view, setView] = useState<JobView>(empty)
  const source = useRef<EventSource | null>(null)

  const follow = useCallback(
    (job: Job) => {
      source.current?.close()
      setView({ ...empty, job })
      const es = jobEvents(job.id)
      source.current = es
      es.addEventListener('progress', (m) => {
        const e = JSON.parse((m as MessageEvent).data) as ProgressEvent
        setView((v) => apply(v, e))
      })
      es.addEventListener('log', (m) => {
        const line = JSON.parse((m as MessageEvent).data) as string
        setView((v) => ({ ...v, log: [...v.log, line].slice(-40) }))
      })
      es.addEventListener('end', (m) => {
        const end = JSON.parse((m as MessageEvent).data) as Job
        setView((v) => ({ ...v, job: end }))
        es.close()
        source.current = null
        qc.invalidateQueries({ queryKey: ['case', role, name] })
        qc.invalidateQueries({ queryKey: ['cases'] })
        qc.invalidateQueries({ queryKey: ['jobs'] })
      })
    },
    [qc, role, name],
  )

  // A job of this case already running (started elsewhere, or before a reload) is followed too.
  useEffect(() => {
    if (running && view.job?.id !== running.id && view.job?.state !== 'running') follow(running)
  }, [running, view.job, follow])

  useEffect(() => () => source.current?.close(), [])

  const start = async (req: RunRequest) => {
    try {
      const job = await startRun(role, name, req)
      qc.invalidateQueries({ queryKey: ['jobs'] })
      follow(job)
    } catch (e) {
      setView({ ...empty, error: (e as Error).message })
    }
  }
  const stop = async () => {
    if (view.job) await stopJob(view.job.id).catch((e: Error) => setView((v) => ({ ...v, error: e.message })))
  }
  return { view, start, stop }
}

function apply(v: JobView, e: ProgressEvent): JobView {
  switch (e.event) {
    case 'start':
      return { ...v, total: e.trials, steps: e.steps }
    case 'trial-start':
    case 'step': {
      const k = keyOf(e)
      const found = v.trials.find((t) => keyOf(t) === k)
      const next: LiveTrial = found
        ? { ...found, step: e.step ?? found.step }
        : { trial: e.trial, example: e.example, variant: e.variant, step: e.step, startedAt: Date.now() }
      return { ...v, trials: found ? v.trials.map((t) => (t === found ? next : t)) : [...v.trials, next] }
    }
    case 'trial': {
      const k = keyOf(e)
      const found = v.trials.find((t) => keyOf(t) === k)
      const next: LiveTrial = { ...(found ?? { trial: e.trial, example: e.example, variant: e.variant, startedAt: Date.now() }), result: e }
      return { ...v, trials: found ? v.trials.map((t) => (t === found ? next : t)) : [...v.trials, next] }
    }
    case 'stored':
      return { ...v, stored: { run: e.run, recorded: e.recorded } }
  }
  return v
}
