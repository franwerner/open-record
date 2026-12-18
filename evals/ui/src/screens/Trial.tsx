import { useQuery } from '@tanstack/react-query'
import { type MouseEvent, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { type CaseDetail, fetchCase, fetchTrial, type Item } from '@/lib/api'
import { Header, Main } from '@/shell/Shell'
import { type JudgedOutcome, num, reducedMotion, type TrialWithJudged, typing, usd, when } from './trial/types'
import './trial.css'

// Trial: one trial of a run, what happened step by step beside the verdict (evals/ui/design/Trial.dc.html),
// from GET /api/runs/{run}/trials/{index} and the case's file (GET /api/cases/{role}/{name}) for what it never
// reached.

const words = {
  es: {
    crumbLabel: 'Dónde estás', cases: 'Casos', runCrumb: (d: string) => `corrida ${d}`, trialCrumb: (i: number) => `intento ${i}`,
    summary: 'Resumen del intento', failed: 'falló', passedW: 'pasó', invalidW: 'inválido', prevLabel: 'Intento anterior', nextLabel: 'Intento siguiente',
    storyLabel: 'Lo que pasó', story: 'Lo que pasó', verdictLabel: 'El veredicto', verdict: 'El veredicto', person: 'la persona', personInitial: 'P', agent: 'el agente',
    notReachedText: 'El intento no llegó a este paso: un chequeo must del paso anterior falló.', seeInStory: 'Ver en la conversación',
    of: (i: number, n: number) => `intento ${i} de ${n}`, reached: (s: number, n: number) => `llegó al paso ${s} de ${n}`,
    tokens: (k: string) => `${k}k tokens nuevos`, secs: (s: string) => `${s} s`,
    effort: (e: string | null) => `effort ${e == null ? '?' : e === '' ? 'por defecto' : e}`,
    kinds: { say: 'un mensaje', talk: 'una conversación', ask: 'una pregunta', change: 'un cambio' } as Record<string, string>,
    passed: 'pasó', failedW: 'falló', unknown: 'no sé', notReached: 'no llegó', stoppedHere: 'se cortó acá', noStep: 'sin llegar',
    how: { judged: 'judge', code: 'code' }, finalKind: 'sobre el store final',
    headPass: 'Pasó: cumplió cada chequeo must.', headStop: (k: string) => `Se cortó en ${k}.`, headFinal: (k: string) => `Falló ${k}, sobre el store final.`,
    headInvalid: (s: string) => `Inválido: ${s}`, headError: (s: string) => `Error: ${s}`,
    toolOpen: 'Mostrar el resultado', loading: 'Cargando…', loadFailed: 'No se pudo leer el intento: ',
  },
  en: {
    crumbLabel: 'Where you are', cases: 'Cases', runCrumb: (d: string) => `run ${d}`, trialCrumb: (i: number) => `trial ${i}`,
    summary: 'Trial summary', failed: 'failed', passedW: 'passed', invalidW: 'invalid', prevLabel: 'Previous trial', nextLabel: 'Next trial',
    storyLabel: 'What happened', story: 'What happened', verdictLabel: 'The verdict', verdict: 'The verdict', person: 'the person', personInitial: 'P', agent: 'the agent',
    notReachedText: 'The trial never got here: a must check of the previous step failed.', seeInStory: 'See it in the conversation',
    of: (i: number, n: number) => `trial ${i} of ${n}`, reached: (s: number, n: number) => `reached step ${s} of ${n}`,
    tokens: (k: string) => `${k}k new tokens`, secs: (s: string) => `${s} s`,
    effort: (e: string | null) => `effort ${e == null ? '?' : e === '' ? 'default' : e}`,
    kinds: { say: 'one message', talk: 'a conversation', ask: 'a question', change: 'a change' } as Record<string, string>,
    passed: 'passed', failedW: 'failed', unknown: 'unknown', notReached: 'not reached', stoppedHere: 'stopped here', noStep: 'not reached',
    how: { judged: 'judge', code: 'code' }, finalKind: 'on the final store',
    headPass: 'Passed: it met every must check.', headStop: (k: string) => `Stopped at ${k}.`, headFinal: (k: string) => `Failed ${k}, on the final store.`,
    headInvalid: (s: string) => `Invalid: ${s}`, headError: (s: string) => `Error: ${s}`,
    toolOpen: 'Show the result', loading: 'Loading…', loadFailed: 'The trial could not be read: ',
  },
}

const TONES = ['salvia', 'marea', 'arena', 'lavanda', 'musgo', 'niebla']
const shortModel = (m: string) => m.replace(/^claude-/, '')
const stepAnchor = (step: string) => `trial-end-${step}`
const toolAnchor = (id: string) => `trial-tool-${id}`

type Check = {
  key: string
  step: string
  status: 'failed' | 'passed' | 'unknown' | 'not-reached'
  how: string
  judged: boolean
  question: string
  why: string
  at: string[]
}

export function Trial() {
  const p = useParams()
  // A new trial starts with nothing open and nothing linked.
  return <TrialView key={`${p.run}/${p.index}`} run={Number(p.run)} index={Number(p.index)} />
}

function TrialView({ run, index }: { run: number; index: number }) {
  const t = useT(words)
  const { lang } = usePrefs()
  const navigate = useNavigate()
  const q = useQuery({ queryKey: ['trial', run, index], queryFn: () => fetchTrial(run, index) as Promise<TrialWithJudged> })
  const bench = q.data?.run.benchmark ?? ''
  const [role, name] = bench.split('/')
  const cq = useQuery({ queryKey: ['case', role, name], queryFn: () => fetchCase(role, name), enabled: !!role && !!name, retry: false })
  const [linked, setLinked] = useState<string | null>(null)
  const [open, setOpen] = useState<Record<string, boolean>>({})

  const of = q.data?.of ?? 0
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (typing(e) || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
      if (e.key === 'ArrowLeft' && index > 0) navigate(`/runs/${run}/trials/${index - 1}`)
      else if (e.key === 'ArrowRight' && index < of - 1) navigate(`/runs/${run}/trials/${index + 1}`)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [run, index, of, navigate])

  if (q.isPending) return (<><Header /><Main><p className="body or-muted">{t.loading}</p></Main></>)
  if (q.error) return (<><Header /><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.loadFailed}{q.error.message}</p></Main></>)
  const tr = q.data
  const cs = cq.data

  const checks = buildChecks(tr, cs, t)
  const firstFail = checks.find((c) => c.status === 'failed' || c.status === 'unknown')
  const sel = linked ?? firstFail?.key ?? null
  const selCheck = checks.find((c) => c.key === sel)
  const lastStep = tr.steps[tr.steps.length - 1]?.id
  // Where a check points in the story: the tool calls that decided it, or the end of its step.
  const targetStep = (c: Check) => (c.step === 'end' ? lastStep : c.step)
  const linkedTools = new Set(selCheck?.at ?? [])
  const linkedEnd = selCheck && !selCheck.at.length && selCheck.status !== 'not-reached' ? targetStep(selCheck) : null

  const pick = (c: Check) => (e: MouseEvent) => {
    e.preventDefault()
    setLinked(c.key)
    if (c.at.length) setOpen((o) => ({ ...o, ...Object.fromEntries(c.at.map((id) => [id, true])) }))
    const id = c.at.length ? toolAnchor(c.at[0]) : stepAnchor(targetStep(c) ?? '')
    requestAnimationFrame(() => {
      const el = document.getElementById(id)
      el?.scrollIntoView({ behavior: reducedMotion() ? 'auto' : 'smooth', block: 'center' })
      el?.focus({ preventScroll: true })
    })
  }

  // The case's steps as its file is now, for the steps the trial never reached.
  const reachedIds = new Set(tr.steps.map((s) => s.id))
  const unreached = (cs?.steps ?? []).filter((s) => !reachedIds.has(s.id))
  const totalSteps = tr.steps.length + unreached.length
  const tone = TONES[index % TONES.length]
  const failedOutcome = (s: { outcomes: JudgedOutcome[] }) => s.outcomes.some((o) => o.weight === 'must' && o.pass !== true)

  const headline = tr.invalid
    ? t.headInvalid(tr.invalid)
    : tr.error
      ? t.headError(tr.error)
      : tr.pass
        ? t.headPass
        : (() => {
            const must = checks.find((c) => c.status !== 'passed' && c.status !== 'not-reached' && weightOf(tr, c.key) === 'must')
            if (!must) return t.headStop(lastStep ?? '—')
            return must.step === 'end' ? t.headFinal(must.key) : t.headStop(must.key)
          })()
  const statusWord = tr.invalid ? t.invalidW : tr.pass ? t.passedW : t.failed
  const statusKey = tr.invalid ? 'unknown' : tr.pass ? 'passed' : 'failed'
  const effort = tr.run.agent_effort

  return (
    <div className="scr-trial">
      <Header>
        <nav aria-label={t.crumbLabel} className="or-mono-sm" style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--ink-muted)', flexWrap: 'wrap' }}>
          <Link to="/" data-cur="act" style={{ color: 'inherit', textDecoration: 'none' }}>{t.cases}</Link><span style={{ color: 'var(--ink-faint)' }}>/</span>
          {role && name ? (
            <><Link to={`/cases/${role}/${name}`} data-cur="act" style={{ color: 'inherit', textDecoration: 'none' }}>{name}</Link><span style={{ color: 'var(--ink-faint)' }}>/</span></>
          ) : null}
          <span>{t.runCrumb(when(tr.run.date, lang))}</span><span style={{ color: 'var(--ink-faint)' }}>/</span>
          <span style={{ color: 'var(--ink)' }}>{t.trialCrumb(index + 1)}</span>
        </nav>
      </Header>
      <Main>
        <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', display: 'grid', gridTemplateColumns: 'auto minmax(0, 1fr) auto', gap: 'var(--space-8)', alignItems: 'center', padding: 'var(--space-8) var(--space-10)' }}>
          <or.ParticleField density={0.5} />
          <div style={{ position: 'relative', display: 'flex', alignItems: 'center', justifyContent: 'center', width: 96, height: 96 }}>
            <or.Pointer tone={tone} state={tr.pass ? 'idle' : 'stuck'} size={48} />
          </div>
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', minWidth: 0 }}>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontSize: 13, color: `var(--status-${statusKey})` }}><or.StatusDot status={statusKey} />{statusWord}</span>
            <h1 style={{ margin: 0, fontSize: 44, lineHeight: '50px', fontWeight: 300, letterSpacing: '-0.02em', color: 'var(--ink)', overflowWrap: 'anywhere' }}>{headline}</h1>
            <div className="or-mono-xs" style={{ display: 'flex', gap: 'var(--space-5)', flexWrap: 'wrap', color: 'var(--ink-muted)' }}>
              <span>{t.reached(tr.steps.length, Math.max(totalSteps, tr.steps.length))}</span>
              <span>{t.secs(num(tr.sec, lang))}</span>
              <span>{t.tokens(num(Math.round(tr.tok[0] / 1000), lang))}</span>
              <span>{usd(tr.cost_usd, lang)}</span>
              {tr.run.agent_model ? <span>{shortModel(tr.run.agent_model)} · {t.effort(effort)}</span> : null}
            </div>
          </div>
          <div style={{ position: 'relative', display: 'flex', alignItems: 'center', gap: 'var(--space-2)' }}>
            <button type="button" className="orc-chip" data-cur="act" onClick={() => navigate(`/runs/${run}/trials/${index - 1}`)} disabled={index <= 0} aria-label={t.prevLabel}><span aria-hidden="true">←</span></button>
            <span className="or-mono-sm" style={{ minWidth: 88, textAlign: 'center' }}>{t.of(index + 1, tr.of)}</span>
            <button type="button" className="orc-chip" data-cur="act" onClick={() => navigate(`/runs/${run}/trials/${index + 1}`)} disabled={index >= tr.of - 1} aria-label={t.nextLabel}><span aria-hidden="true">→</span></button>
          </div>
        </section>

        <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1.45fr) minmax(0, 1fr)', gap: 'var(--space-8)', alignItems: 'start' }}>
          <section aria-label={t.storyLabel} style={{ display: 'flex', flexDirection: 'column', minWidth: 0 }}>
            <h2 className="orc-h2">{t.story}</h2>
            {tr.steps.map((s, si) => {
              const stopped = failedOutcome(s) || !!s.error
              const lastAgent = s.items.map((it) => it.kind).lastIndexOf('agent')
              const kind = t.kinds[s.type]
              return (
                <div key={s.id} id={lastAgent < 0 ? stepAnchor(s.id) : undefined} tabIndex={lastAgent < 0 ? -1 : undefined} className="or-enter" style={{ ['--i' as string]: 2 + si, display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', outline: 'none' }}>
                  <div className="orc-step">
                    <span className="or-mono" style={{ fontSize: 15, fontWeight: 500 }}>{si + 1} · {s.id}</span>
                    {kind ? <span style={{ fontSize: 13, color: 'var(--ink-muted)' }}>{kind}</span> : null}
                    <span style={{ flex: 1 }} />
                    <span className="or-mono-xs" style={{ color: stopped ? 'var(--status-failed)' : 'var(--status-passed)' }}>{stopped ? t.stoppedHere : t.passed}</span>
                  </div>
                  {s.items.map((it, ii) => (
                    <StoryItem
                      key={it.kind === 'tool' ? it.id : `${it.kind}-${ii}`}
                      it={it}
                      t={t}
                      tone={tone}
                      open={it.kind === 'tool' && !!open[it.id]}
                      toggle={() => it.kind === 'tool' && setOpen((o) => ({ ...o, [it.id]: !o[it.id] }))}
                      linked={it.kind === 'tool' ? linkedTools.has(it.id) : ii === lastAgent && linkedEnd === s.id}
                      anchor={ii === lastAgent ? stepAnchor(s.id) : undefined}
                      secs={ii === lastAgent ? t.secs(num(s.sec, lang)) : ''}
                    />
                  ))}
                  {s.error ? <p className="or-mono-xs" style={{ margin: 0, color: 'var(--status-failed)' }}>{s.error}</p> : null}
                </div>
              )
            })}
            {unreached.map((s, ui) => {
              const si = tr.steps.length + ui
              const kind = t.kinds[s.type]
              return (
                <div key={s.id} className="or-enter" style={{ ['--i' as string]: 2 + si, display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
                  <div className="orc-step">
                    <span className="or-mono" style={{ fontSize: 15, fontWeight: 500 }}>{si + 1} · {s.id}</span>
                    {kind ? <span style={{ fontSize: 13, color: 'var(--ink-muted)' }}>{kind}</span> : null}
                    <span style={{ flex: 1 }} />
                    <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.noStep}</span>
                  </div>
                  <p style={{ margin: 0, fontSize: 14, color: 'var(--ink-faint)' }}>{t.notReachedText}</p>
                </div>
              )
            })}
          </section>

          <section aria-label={t.verdictLabel} style={{ position: 'sticky', top: 24, display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', minWidth: 0 }}>
            <h2 className="orc-h2">{t.verdict}</h2>
            {checks.map((c, i) => {
              const color = c.status === 'failed' ? 'var(--status-failed)' : c.status === 'passed' ? 'var(--status-passed)' : c.status === 'unknown' ? 'var(--status-unknown)' : 'var(--ink-faint)'
              const word = { failed: t.failedW, passed: t.passed, unknown: t.unknown, 'not-reached': t.notReached }[c.status]
              const reachable = c.status !== 'not-reached' && (c.at.length > 0 || !!targetStep(c))
              return (
                <div key={c.key} className={`orc-check or-enter${c.status === 'failed' ? ' is-fail' : ''}${sel === c.key ? ' is-sel' : ''}`} style={{ ['--i' as string]: 3 + i }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 13, color }}><or.StatusDot status={c.status} />{word}</span>
                    <span className="or-mono-sm" style={{ fontWeight: 500 }}>{c.key}</span>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{c.how}{c.step === 'end' ? ` · ${t.finalKind}` : ''}</span>
                    <or.Icon name={c.judged ? 'gavel' : 'braces'} size={12} />
                  </div>
                  <span style={{ fontSize: 13, lineHeight: '20px', color: 'var(--ink-muted)' }}>{c.question}</span>
                  {c.why && c.why !== 'unchanged' ? <span style={{ fontSize: 14, lineHeight: '21px', color: 'var(--ink-2)', overflowWrap: 'anywhere' }}>{c.why}</span> : null}
                  {reachable ? (
                    <a href={`#${c.at.length ? toolAnchor(c.at[0]) : stepAnchor(targetStep(c) ?? '')}`} className="orc-link" data-cur="act" onClick={pick(c)}>
                      {t.seeInStory} <or.Icon name="chevronRight" size={12} />
                    </a>
                  ) : null}
                </div>
              )
            })}
          </section>
        </div>
      </Main>
    </div>
  )
}

type Words = (typeof words)['es']

function StoryItem({ it, t, tone, open, toggle, linked, anchor, secs }: { it: Item; t: Words; tone: string; open: boolean; toggle: () => void; linked: boolean; anchor?: string; secs: string }) {
  if (it.kind !== 'tool' && it.kind === 'person')
    return (
      <div className="orc-msg is-person">
        <span className="orc-msg-who"><span className="or-avatar" aria-hidden="true" style={{ width: 16, height: 16, fontSize: 10 }}>{t.personInitial}</span>{t.person}</span>
        <span className="orc-msg-text">{it.text}</span>
      </div>
    )
  if (it.kind !== 'tool')
    return (
      <div className={`orc-msg${linked ? ' is-linked' : ''}`} id={anchor} tabIndex={anchor ? -1 : undefined}>
        <span className="orc-msg-who"><or.Pointer tone={tone} size={16} />{t.agent}<span style={{ flex: 1 }} />{secs}</span>
        <span className="orc-msg-text">{it.text}</span>
      </div>
    )
  const isOr = /^openrecord\b/.test(it.summary) || it.tool === 'Skill'
  const showRes = open && !!it.result
  return (
    <div className={`orc-tool${linked ? ' is-linked' : ''}`} id={toolAnchor(it.id)} tabIndex={-1}>
      <button type="button" className="orc-tool-row" data-cur="act" onClick={toggle} aria-expanded={showRes} aria-label={`${t.toolOpen}: ${it.summary}`}>
        <or.Icon name={showRes ? 'chevronDown' : 'chevronRight'} size={12} />
        <span className="or-mono-xs" style={{ color: it.is_error ? 'var(--status-failed)' : 'var(--ink-faint)', overflow: 'hidden', textOverflow: 'ellipsis' }}>{it.tool.toLowerCase()}</span>
        <span className={`orc-cmd${isOr ? ' is-or' : ''}`} title={it.summary}>{it.summary}</span>
      </button>
      {showRes ? <pre className={`orc-res${it.is_error ? ' is-error' : ''}`}>{it.result}</pre> : null}
    </div>
  )
}

const weightOf = (tr: TrialWithJudged, key: string) =>
  [...tr.steps.flatMap((s) => s.outcomes), ...tr.final].find((o) => o.key === key)?.weight

// buildChecks: every outcome of the trial, failed first, then the judge's unknowns, the passed ones, and the
// checks of the case's file the trial never reached (only when it failed: a passing trial reached them all).
function buildChecks(tr: TrialWithJudged, cs: CaseDetail | undefined, t: Words): Check[] {
  const how = (weight: string, judged: boolean) => `${weight} · ${judged ? t.how.judged : t.how.code}`
  const outcomes = [...tr.steps.flatMap((s) => s.outcomes), ...tr.final]
  const seen = new Set(outcomes.map((o) => o.key))
  const got: Check[] = outcomes.map((o) => ({
    key: o.key,
    step: o.step,
    status: o.pass === true ? 'passed' : o.pass === false ? 'failed' : 'unknown',
    how: how(o.weight, o.how === 'judged'),
    judged: o.how === 'judged',
    question: o.judged?.[0]?.question ?? o.label,
    why: o.why,
    at: o.at ?? [],
  }))
  const missing: Check[] =
    tr.pass || !cs
      ? []
      : [...cs.steps.flatMap((s) => s.checks.map((c) => ({ c, step: s.id }))), ...cs.final.map((c) => ({ c, step: 'end' }))]
          .filter(({ c }) => !seen.has(c.key))
          .map(({ c, step }) => ({ key: c.key, step, status: 'not-reached', how: how(c.weight, c.judged), judged: c.judged, question: c.label, why: '', at: [] }))
  const rank = { failed: 0, unknown: 1, passed: 2, 'not-reached': 3 }
  return [...got, ...missing].map((c, i) => ({ c, i })).sort((a, b) => rank[a.c.status] - rank[b.c.status] || a.i - b.i).map(({ c }) => c)
}

