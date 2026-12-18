import { useQueries, useQuery, useQueryClient } from '@tanstack/react-query'
import { type MouseEvent, type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { fetchCase, fetchCases, fetchComparison, fetchJudgeQueue, fetchRun, type GridTrial, type Run, type RunDetail } from '@/lib/api'
import { CaseForm } from '@/screens/case/CaseForm'
import { type Cell, cellOf, type Column, columns, dayRange, describe, passAtK, passPowK, runLabel, runStatus, shortModel, stepState, stopOf, trialName } from '@/screens/case/derive'
import { JudgePanel } from '@/screens/case/JudgePanel'
import { RunPanel } from '@/screens/case/RunPanel'
import { useJob } from '@/screens/case/useJob'
import { useTilt } from '@/shell/cursor'
import { Header, Main, useRunning } from '@/shell/Shell'
import './case.css'

// Case: one case, its last run and how it got there (evals/ui/design/Case.dc.html), from GET /api/cases/{role}/{name}
// and its runs. ?run=<id> picks the run shown, ?compare=<a>,<b> compares two, ?panel=run|edit|judge opens a panel.

type Panel = 'run' | 'edit' | 'judge'
const FIELD_RUNS = 8 // the runs the 3D field and pass@k read in detail, newest
const stColor: Record<string, string> = { passed: 'var(--status-passed)', failed: 'var(--status-failed)', 'not-reached': 'var(--line-strong)' }
const caseDot: Record<string, string> = { failing: 'failing', unstable: 'unstable', passing: 'passing', never: 'never-ran' }
const caseColor: Record<string, string> = { failing: 'var(--status-failed)', unstable: 'var(--status-unstable)', passing: 'var(--status-passed)', never: 'var(--ink-faint)' }
const cellCls: Record<Cell, string> = { passed: 'or-cell-passed', failed: 'or-cell-failed', unknown: 'or-cell-unknown', 'not-reached': 'or-cell-hatch' }

// Tilt is the 3D field's frame, tilted toward the mouse; mounted only once the field has rows.
function Tilt({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null)
  useTilt(ref)
  return (
    <div className="orc-tilt" ref={ref} data-cur="act">
      <div className="orc-tilt-in">{children}</div>
    </div>
  )
}

export function Case() {
  const t = useT('case')
  const { lang } = usePrefs()
  const qc = useQueryClient()
  const { role = '', name = '' } = useParams()
  const [params, setParams] = useSearchParams()
  const panel = (['run', 'edit', 'judge'].includes(params.get('panel') ?? '') ? params.get('panel') : null) as Panel | null
  const setParam = (k: string, v: string | null) =>
    setParams((p) => {
      const n = new URLSearchParams(p)
      if (v == null) n.delete(k)
      else n.set(k, v)
      return n
    })
  const openPanel = (p: Panel | null) => setParam('panel', p)

  const detail = useQuery({ queryKey: ['case', role, name], queryFn: () => fetchCase(role, name) })
  const cases = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const benchmark = `${role}/${name}`
  const queue = useQuery({ queryKey: ['judge-queue', benchmark], queryFn: () => fetchJudgeQueue(benchmark), enabled: panel === 'judge' })
  const runningJob = useRunning().find((j) => j.case === benchmark)
  const job = useJob(role, name, runningJob)

  const runs = detail.data?.runs ?? []
  const byId = (id: number) => runs.findIndex((r) => r.id === id)
  const cmp = (params.get('compare') ?? '').split(',').map(Number).filter((x) => x > 0)
  const compare = cmp.length === 2 && byId(cmp[0]) >= 0 && byId(cmp[1]) >= 0
  const picked = Number(params.get('run'))
  const selIdx = compare ? byId(cmp[1]) : picked && byId(picked) >= 0 ? byId(picked) : runs.length - 1
  const sel: Run | undefined = runs[selIdx]
  const aIdx = compare ? byId(cmp[0]) : -1

  // The details of the newest runs (the field, pass@k) and of the runs shown or compared.
  const fieldRuns = runs.slice(-FIELD_RUNS)
  const wanted = [...new Set([...fieldRuns.map((r) => r.id), ...(sel ? [sel.id] : []), ...(compare ? cmp : [])])]
  const details = useQueries({ queries: wanted.map((id) => ({ queryKey: ['run', id], queryFn: () => fetchRun(id) })) })
  const detailOf = (id?: number): RunDetail | undefined => (id == null ? undefined : details[wanted.indexOf(id)]?.data)
  const selDetail = detailOf(sel?.id)
  const comparison = useQuery({ queryKey: ['compare', cmp[0], cmp[1]], queryFn: () => fetchComparison(cmp[0], cmp[1]), enabled: compare })

  const [onlyFailed, setOnlyFailed] = useState(false)
  const [open, setOpen] = useState<Record<string, boolean> | null>(null)
  const [selStep, setSelStep] = useState<string | null>(null)

  // Esc closes the panel; r opens the run panel, as the navigation says.
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLElement && /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName)
      if (e.key === 'Escape' && panel) openPanel(null)
      else if (e.key === 'r' && !typing && !panel && !e.metaKey && !e.ctrlKey && !e.altKey) openPanel('run')
    }
    window.addEventListener('keydown', key)
    return () => window.removeEventListener('keydown', key)
  })

  const label = useMemo(() => runLabel(runs, lang), [runs, lang])
  const num = new Intl.NumberFormat(lang)
  const compact = new Intl.NumberFormat(lang, { notation: 'compact', maximumFractionDigits: 0 })
  const usd = new Intl.NumberFormat(lang, { style: 'currency', currency: 'USD' })
  const money = (v: number | null | undefined) => (v == null ? t.none : usd.format(v))
  const list = (xs: string[]) => new Intl.ListFormat(lang, { type: 'conjunction' }).format(xs)

  if (detail.isPending) return (<div className="scr-case" style={{ display: 'contents' }}><Header /><Main><p className="body or-muted">{t.loading}</p></Main></div>)
  if (detail.error) return (<div className="scr-case" style={{ display: 'contents' }}><Header /><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.failed}{detail.error.message}</p></Main></div>)
  const c = detail.data
  const status = cases.data?.find((x) => x.role === role && x.name === name)?.status ?? 'never'
  const cols = columns(c)
  const grid = selDetail?.grid ?? null
  const trials: GridTrial[] = grid?.trials ?? []
  const nChecks = cols.reduce((s, col) => s + col.checks.length, 0)
  const nJudged = cols.reduce((s, col) => s + col.checks.filter((k) => k.judged).length, 0)

  // ---- hero ----
  const failedTrials = trials.filter((x) => !x.pass)
  const stopKeys = [...new Set(failedTrials.map((x) => stopOf(x)?.key ?? (x.error ? t.trialError : x.invalid ? t.trialInvalid : '?')))]
  const verdictB = !sel ? '' : !grid ? '' : !failedTrials.length ? t.noneStopped
    : failedTrials.length === 1 ? t.stoppedOne(stopKeys[0])
      : stopKeys.length === 1 ? t.stoppedAll(failedTrials.length, stopKeys[0]) : t.stoppedMany(list(stopKeys))
  const avg = (f: (x: GridTrial) => number) => (trials.length ? trials.reduce((s, x) => s + f(x), 0) / trials.length : null)
  const sec = avg((x) => x.sec)
  const tok = avg((x) => x.tok[0])
  const nCaseSteps = Math.max(1, c.steps.length)
  const fieldRows = (() => {
    const max = Math.max(0, ...fieldRuns.map((r) => detailOf(r.id)?.grid?.trials.length ?? r.trials ?? 0))
    return Array.from({ length: max }, (_, i) => ({
      role: t.trialN(i + 1),
      cells: fieldRuns.map((r) => {
        const tr = detailOf(r.id)?.grid?.trials[i]
        return tr ? { rate: Math.min(1, tr.steps / nCaseSteps), status: tr.pass ? 'passed' : tr.invalid ? 'unknown' : 'failed' } : { rate: 0, status: 'not-reached' }
      }),
    }))
  })()
  const cw = Math.min(44, 330 / (0.866 * Math.max(1, fieldRows.length + fieldRuns.length)))
  const maxH = (cw * 104) / 44
  const fox = 100 + fieldRows.length * cw * 0.866
  const foy = 24 + maxH
  const fh = Math.max(200, foy + (fieldRows.length + fieldRuns.length) * cw * 0.5 + 22)

  // ---- workflow ribbon and grid ----
  const stepLabel = (col: Column) => (col.step === 'end' ? t.atEnd : `${col.index + 1} · ${col.step}`)
  const stateOf = (col: Column) => stepState(cols, col, trials)
  const firstStop = cols.find((col) => grid && stateOf(col).state === 'failed')?.step
  const openSteps = open ?? (firstStop ? { [firstStop]: true } : {})
  const curStep = selStep ?? firstStop ?? null
  const ribbon = cols.filter((col) => col.step !== 'end' || col.checks.length).map((col) => {
    const s = stateOf(col)
    const who = list(s.stopped.map((x) => t.trialN(x.trial)))
    const passed = s.ran.filter((x) => !s.stopped.includes(x)).length
    const st = !grid ? 'not-reached' : s.state
    const meta = !sel ? t.notRun : !grid ? t.none : s.state === 'not-reached' ? t.notReached : s.state === 'failed' ? t.stoppedHere(who, s.stopped.length) : t.stepPassing(passed, s.ran.length)
    return { col, st, meta }
  })
  const pickStep = (step: string) => {
    setSelStep(step)
    setOpen({ ...openSteps, [step]: true })
    document.getElementById(`grp-${step}`)?.scrollIntoView({ behavior: window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'nearest' })
  }
  let rowI = 6
  const groups = cols.filter((col) => col.checks.length).map((col) => {
    const cells = (key: string) => trials.map((x) => cellOf(x.cells[key]))
    const rows = col.checks.filter((k) => !onlyFailed || cells(k.key).includes('failed'))
    const all = col.checks.map((k) => cells(k.key))
    const ok = all.filter((v) => v.length > 0 && v.every((x) => x === 'passed')).length
    const none = all.every((v) => v.every((x) => x === 'not-reached'))
    const failed = all.some((v) => v.includes('failed'))
    return {
      col, open: !!openSteps[col.step], hidden: onlyFailed && !rows.length, color: failed ? 'var(--status-failed)' : 'var(--ink-muted)',
      summary: none ? t.notReached : t.groupPassing(ok, col.checks.length),
      rows: rows.map((k) => ({ ...k, i: rowI++, cells: cells(k.key) })),
    }
  }).filter((g) => !g.hidden)
  const gridCols = `20px minmax(0,1fr) repeat(${Math.max(1, trials.length)}, 28px) 56px`
  let reasonI = 6
  const reasons = failedTrials.map((x) => {
    const o = stopOf(x)
    return {
      x, i: reasonI++, key: o?.key ?? '', judged: o?.how === 'judged',
      says: x.error ? t.trialError : x.invalid ? t.trialInvalid : o?.pass == null ? t.judgeUnsure : o.how === 'judged' ? t.judgeSays : t.codeSays,
      text: x.error || x.invalid || (o?.why ?? '').replace(/^(no|yes|unknown):\s*/i, ''),
    }
  })

  // ---- evolution ----
  const chartRuns = runs.map((r) => ({ atk: passAtK(r, detailOf(r.id)), powk: passPowK(r), cost: r.cost_usd ?? 0, label: label(r) }))
  const timeline = runs.map((r) => ({
    date: label(r), status: runStatus(r), powk: passAtK(r, detailOf(r.id)), model: shortModel(r.agent_model), effort: r.agent_effort,
    kept: !r.recorded, tag: compare ? (r.id === cmp[0] ? 'A' : r.id === cmp[1] ? 'B' : '') : '',
  }))
  const chartSel = compare ? [aIdx, selIdx] : selIdx >= 0 ? [selIdx] : []
  const flipCompare = () => {
    if (compare) setParam('compare', null)
    else if (runs.length >= 2) {
      const b = Math.max(1, selIdx)
      setParam('compare', `${runs[b - 1].id},${runs[b].id}`)
    }
  }
  const pickRun = (e: MouseEvent<HTMLDivElement>) => {
    const btn = (e.target as HTMLElement).closest('.or-rtl-run')
    if (!btn) return
    const idx = [...e.currentTarget.querySelectorAll('.or-rtl-run')].indexOf(btn)
    if (idx < 0) return
    if (!compare) return setParam('run', String(runs[idx].id))
    if (idx < selIdx) setParam('compare', `${runs[idx].id},${runs[selIdx].id}`)
    else if (idx > aIdx && idx !== selIdx) setParam('compare', `${runs[aIdx].id},${runs[idx].id}`)
  }

  // ---- compare ----
  const runA = compare ? runs[aIdx] : undefined
  const dA = detailOf(runA?.id)
  const dB = compare ? selDetail : undefined
  const mxCols = cols.filter((col) => col.checks.length)
  const flat = mxCols.flatMap((col) => col.checks)
  const mxRows = compare
    ? [
        ...(dA?.grid?.trials ?? []).map((x) => ({ label: t.inRun('A', x.index + 1), sub: runA ? label(runA) : '', cells: flat.map((k) => cellOf(x.cells[k.key])), invalid: !!x.invalid })),
        ...(dB?.grid?.trials ?? []).map((x, i) => ({ label: t.inRun('B', x.index + 1), sub: sel ? label(sel) : '', cells: flat.map((k) => cellOf(x.cells[k.key])), invalid: !!x.invalid, divider: i === 0 })),
      ]
    : []
  const cmpChecks = comparison.data?.checks ?? []
  const mxHi = flat.map((k, i) => (cmpChecks.find((x) => x.key === k.key)?.changed ? i : -1)).filter((i) => i >= 0)
  const countOf = (g: { passed: number; of: number } | null) => (g ? t.ofN(g.passed, g.of) : t.chMissing)
  const changed = cmpChecks.filter((x) => x.changed)
  const same = cmpChecks.filter((x) => !x.changed)
  const sameAllPass = same.every((x) => x.after && x.after.of > 0 && x.after.passed === x.after.of)
  let chI = 6
  const changes = [
    ...changed.map((x) => ({
      i: chI++, key: x.key, text: t.chCounts(countOf(x.before), countOf(x.after)),
      status: !x.after || x.after.of === 0 ? 'not-reached' : x.after.passed === x.after.of ? 'passed' : 'failed',
    })),
    ...(same.length ? [{ i: chI++, key: same.map((x) => x.key).join(', '), text: sameAllPass ? t.chSame : t.chSameAny, status: sameAllPass ? 'passed' : 'unknown' }] : []),
  ]

  const closeFromSheet = (e: MouseEvent<HTMLDivElement>) => {
    if ((e.target as HTMLElement).closest('.or-sheet-head button')) openPanel(null)
  }
  const nTrials = job.view.total || job.view.trials.length
  const panelTitle = panel === 'run' ? (job.view.job ? (job.view.job.state === 'running' ? t.pRunTitle(nTrials) : t.pRunTitleDone(nTrials)) : t.pRunTitleIdle) : panel === 'edit' ? name : t.pJudgeTitle
  const panelEyebrow = panel === 'run' ? t.pRunEyebrow(benchmark) : panel === 'edit' ? t.pEditEyebrow : t.pJudgeEyebrow(queue.data?.counts.total ?? 0)
  const panelW = panel === 'edit' ? 680 : 520
  const eyebrow = [role, c.kind, c.fixture ? `${t.fixture} ${c.fixture}` : ''].filter(Boolean).join(' · ').toUpperCase()

  return (
    <div className="scr-case" style={{ display: 'contents' }}>
      <Header>
        <nav aria-label={t.crumbLabel} className="or-mono-sm" style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--ink-muted)' }}>
          <Link to="/" data-cur="act" style={{ color: 'inherit', textDecoration: 'none' }}>{t.cases}</Link>
          <span style={{ color: 'var(--ink-faint)' }}>/</span>
          <span>{role}</span>
          <span style={{ color: 'var(--ink-faint)' }}>/</span>
          <span style={{ color: 'var(--ink)' }} aria-current="page">{name}</span>
        </nav>
      </Header>
      <Main gap="var(--space-10)">
        <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', display: 'grid', gridTemplateColumns: 'minmax(0, 1.25fr) minmax(0, 1fr)', gap: 'var(--space-8)', alignItems: 'center', padding: 'var(--space-10) var(--space-8) var(--space-8) var(--space-12)' }}>
          <or.ParticleField density={0.7} />
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-5)', minWidth: 0 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-3)', flexWrap: 'wrap' }}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontSize: 13, color: caseColor[status] }}><or.StatusDot status={caseDot[status]} />{t.status[status]}</span>
              <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{eyebrow}</span>
            </div>
            <h1 style={{ margin: 0, fontFamily: 'var(--font-display)', fontStretch: '87.5%', fontSize: 44, lineHeight: '50px', fontWeight: 500, letterSpacing: '-0.03em', color: 'var(--ink)', overflowWrap: 'anywhere' }}>{name}</h1>
            <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)', maxWidth: 560 }}>{c.error ?? describe(c)}</p>
            <p style={{ margin: 0, fontSize: 30, lineHeight: '36px', fontWeight: 300, letterSpacing: '-0.01em', color: 'var(--ink)' }}>
              {sel && sel.trials != null ? t.verdictA(sel.trials_passed ?? 0, sel.trials) : t.noRuns} <span style={{ color: 'var(--ink-muted)' }}>{verdictB}</span>
            </p>
            <div style={{ display: 'flex', gap: 'var(--space-3)', flexWrap: 'wrap', alignItems: 'center' }}>
              <button type="button" className="orc-btn is-primary" data-cur="act" onClick={() => openPanel('run')}><or.Icon name="play" size={14} />{t.run}</button>
              <button type="button" className="orc-btn" data-cur="act" onClick={() => openPanel('edit')}><or.Icon name="pencil" size={14} />{t.edit}</button>
              <button type="button" className="orc-btn" data-cur="act" onClick={() => openPanel('judge')}><or.Icon name="gavel" size={14} />{t.judge}</button>
            </div>
          </div>
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', minWidth: 0 }}>
            {fieldRows.length > 0 && (
              <Tilt>
                  <or.CaseField bare rows={fieldRows} width={380} height={fh} cell={cw} originX={fox} originY={foy} maxHeight={maxH} caption={t.fieldCaption} label={t.fieldLabel} style={{ width: '100%' }} />
              </Tilt>
            )}
            <div className="or-mono-xs" style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 'var(--space-3)', color: 'var(--ink-muted)' }}>
              <span style={{ display: 'flex', flexDirection: 'column', gap: 2 }}><span style={{ color: 'var(--ink-faint)' }}>{t.agent}</span><span style={{ color: 'var(--ink)' }}>{sel ? `${shortModel(sel.agent_model) || t.none} · ${sel.agent_effort == null ? '?' : sel.agent_effort || t.pClaudeDefault}` : t.none}</span></span>
              <span style={{ display: 'flex', flexDirection: 'column', gap: 2 }}><span style={{ color: 'var(--ink-faint)' }}>{t.perTrial}</span><span style={{ color: 'var(--ink)' }}>{sec != null && tok != null ? t.perTrialValue(num.format(Math.round(sec)), compact.format(tok)) : t.none}</span></span>
              <span style={{ display: 'flex', flexDirection: 'column', gap: 2 }}><span style={{ color: 'var(--ink-faint)' }}>{t.cost}</span><span style={{ color: 'var(--ink)' }}>{money(sel?.cost_usd)}</span></span>
              <span style={{ display: 'flex', flexDirection: 'column', gap: 2 }}><span style={{ color: 'var(--ink-faint)' }}>{t.version}</span><span style={{ color: 'var(--ink)' }} title={sel?.version}>{sel?.version ? sel.version.replace(/-g[0-9a-f]+(-dirty)?$/, '') : t.none}</span></span>
            </div>
          </div>
        </section>

        <section aria-label={t.flow} className="or-enter" style={{ ['--i' as string]: 2, display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
          <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 'var(--space-4)', flexWrap: 'wrap' }}>
            <h2 className="orc-h2">{t.flowTitle}</h2>
            <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.flowMeta(c.steps.length, nChecks, nJudged)}</span>
          </div>
          <div className="orc-rib" role="list">
            {ribbon.map((s, i) => (
              <span key={s.col.step} style={{ display: 'contents' }}>
                <button type="button" className={`orc-rib-s or-enter${curStep === s.col.step ? ' is-on' : ''}`} data-cur="act" onClick={() => pickStep(s.col.step)} role="listitem" style={{ ['--i' as string]: 3 + i }}>
                  <span className="orc-rib-bar" style={{ background: stColor[s.st] }} />
                  <span className="orc-rib-n">{stepLabel(s.col)}</span>
                  <span className="orc-rib-m">{t.kinds[s.col.type] ?? s.col.type}</span>
                  <span className="orc-rib-m" style={{ color: s.st === 'failed' ? 'var(--status-failed)' : 'var(--ink-muted)' }}>{s.meta}</span>
                </button>
                {i < ribbon.length - 1 && <span className="orc-rib-arrow" aria-hidden="true">→</span>}
              </span>
            ))}
          </div>
        </section>

        <section aria-label={t.evolution} className="or-enter" style={{ ['--i' as string]: 3, display: 'grid', gridTemplateColumns: 'minmax(0, 1.6fr) minmax(0, 1fr)', gap: 'var(--space-6)', alignItems: 'stretch' }}>
          <div className="orc-card">
            <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 'var(--space-3)', flexWrap: 'wrap' }}>
              <h2 className="orc-h2">{t.evoTitle}</h2>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.evoMeta(runs.length, dayRange(runs, lang))}</span>
            </div>
            {runs.length > 0 ? <or.PassChart runs={chartRuns} selected={chartSel} width={640} height={200} label={t.chartLabel} /> : <span className="body-sm or-muted">{t.noRuns}</span>}
          </div>
          <div className="orc-card">
            <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 'var(--space-3)' }}>
              <h2 className="orc-h2">{t.runsTitle}</h2>
              <button type="button" className="orc-chip" data-cur="act" aria-pressed={compare} onClick={flipCompare} disabled={runs.length < 2} title={runs.length < 2 ? t.needTwo : undefined}>{t.compareBtn}</button>
            </div>
            {/* RunTimeline's buttons carry no handler of their own: a click is read here, by its position. */}
            {/* biome-ignore lint: the buttons inside are the interactive elements */}
            <div onClick={pickRun} title={compare ? t.pickCompareHint : t.pickHint}>
              <or.RunTimeline runs={timeline} selected={chartSel} />
            </div>
            <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.keptNote}</span>
          </div>
        </section>

        {!compare && (
          <section aria-label={t.gridLabel} className="or-enter" style={{ ['--i' as string]: 4, display: 'grid', gridTemplateColumns: 'minmax(0, 1.25fr) minmax(0, 1fr)', gap: 'var(--space-6)', alignItems: 'start' }}>
            <div className="orc-card">
              <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 'var(--space-3)', flexWrap: 'wrap' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{sel ? t.gridEyebrow(label(sel), sel.recorded, sel.trials_passed ?? 0, sel.trials ?? 0) : t.none}</span>
                  <h2 className="orc-h2">{t.gridTitle}</h2>
                </div>
                <button type="button" className="orc-chip" data-cur="act" aria-pressed={onlyFailed} onClick={() => setOnlyFailed(!onlyFailed)}>{t.onlyFailed}</button>
              </div>
              {!sel && <span className="body-sm or-muted">{t.noRuns}</span>}
              {sel && !selDetail && <span className="body-sm or-muted">{t.loadingRun}</span>}
              {selDetail && !grid && <span className="body-sm or-muted">{t.noGrid(selDetail.problem ?? t.none)}</span>}
              {grid && (
                <>
                  <div className="or-mono-xs orc-gr-head" style={{ gridTemplateColumns: gridCols }}>
                    <span />
                    <span>{t.colCheck}</span>
                    {trials.map((x, i) => <span key={x.index} style={{ textAlign: 'center' }} title={trialName(x)}>{t.trialN(i + 1)}</span>)}
                    <span style={{ textAlign: 'right' }}>{t.colPassed}</span>
                  </div>
                  {groups.map((g) => (
                    <div className="orc-gr" id={`grp-${g.col.step}`} key={g.col.step}>
                      <button type="button" className="orc-gr-h" data-cur="act" onClick={() => { setOpen({ ...openSteps, [g.col.step]: !g.open }); setSelStep(g.col.step) }} aria-expanded={g.open}>
                        <or.Icon name={g.open ? 'chevronDown' : 'chevronRight'} size={14} />
                        <span><span className="or-mono-sm" style={{ fontWeight: 500 }}>{stepLabel(g.col)}</span> <span style={{ fontSize: 12, color: 'var(--ink-muted)' }}>· {t.kinds[g.col.type] ?? g.col.type}</span></span>
                        <span className="or-mono-xs" style={{ color: g.color }}>{g.summary}</span>
                      </button>
                      {g.open && g.rows.map((r) => (
                        <div className="orc-gr-row or-enter" key={r.key} style={{ ['--i' as string]: r.i, gridTemplateColumns: gridCols }}>
                          <span />
                          <span style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0 }}>
                            <span className="or-mono-sm">{r.key}</span>
                            <span style={{ fontSize: 12, color: 'var(--ink-muted)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }} title={r.label}>{r.label}</span>
                            <span title={r.judged ? t.judgedBy.judge : t.judgedBy.code} style={{ display: 'inline-flex' }}><or.Icon name={r.judged ? 'gavel' : 'braces'} size={12} /></span>
                          </span>
                          {r.cells.map((v, i) => (
                            <span key={i} style={{ display: 'flex', justifyContent: 'center' }}>
                              <span className={`or-cell or-cell-lg ${cellCls[v]}`} title={t.cell[v]} role="img" aria-label={`${t.trialN(i + 1)} · ${t.cell[v]}`} />
                            </span>
                          ))}
                          <span className="or-mono-xs" style={{ textAlign: 'right', color: 'var(--ink-muted)' }}>{t.ofN(r.cells.filter((v) => v === 'passed').length, trials.length)}</span>
                        </div>
                      ))}
                    </div>
                  ))}
                </>
              )}
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
              <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{reasons.length && reasons.every((r) => r.judged) ? t.whyEyebrowJudge : t.whyEyebrow}</span>
              {grid && !reasons.length && <span className="body-sm or-muted">{t.noFailures}</span>}
              {sel && reasons.map((r) => (
                <Link key={r.x.index} to={`/runs/${sel.id}/trials/${r.x.index}`} className="orc-why or-enter" data-cur="open" style={{ ['--i' as string]: r.i }}>
                  <span className="or-mono-sm" style={{ color: 'var(--status-failed)' }}>{trialName(r.x)}</span>
                  <span style={{ display: 'flex', flexDirection: 'column', gap: 6, minWidth: 0 }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                      <or.Icon name={r.judged ? 'gavel' : 'braces'} size={12} />
                      <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{r.key ? `${r.key} · ` : ''}{r.says}</span>
                    </span>
                    <span style={{ fontSize: 14, lineHeight: '21px', color: 'var(--ink-2)' }}>{r.text}</span>
                  </span>
                  <or.Icon name="chevronRight" size={16} />
                </Link>
              ))}
              {reasons.length > 0 && <span className="or-mono-xs" style={{ color: 'var(--ink-faint)', padding: '0 4px' }}>{t.reasonsNote}</span>}
            </div>
          </section>
        )}

        {compare && runA && sel && (
          <section aria-label={t.compareLabel} className="or-enter" style={{ ['--i' as string]: 4, display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
            {(comparison.data?.warnings ?? []).map((w) => <or.WarningBand key={w}>{w}</or.WarningBand>)}
            {comparison.error && <or.WarningBand>{comparison.error.message}</or.WarningBand>}
            <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1.4fr) minmax(0, 1fr)', gap: 'var(--space-6)', alignItems: 'start' }}>
              <div className="orc-card">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.cmpEyebrow(label(runA), !runA.recorded, label(sel), !sel.recorded)}</span>
                  <h2 className="orc-h2">{t.cmpTitle(runA.trials_passed ?? 0, sel.trials_passed ?? 0)}</h2>
                </div>
                {dA && dB ? (
                  <or.CheckMatrix label={t.mxLabel} steps={mxCols.map((col) => ({ name: col.step === 'end' ? t.atEnd : col.step, checks: col.checks.map((k) => ({ key: k.key, kind: k.judged ? 'judge' : 'code', weight: k.weight })) }))} rows={mxRows} highlight={mxHi} />
                ) : (
                  <span className="body-sm or-muted">{t.loadingRun}</span>
                )}
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
                <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.changedEyebrow}</span>
                {comparison.data && !changed.length && <span className="body-sm or-muted">{t.noChanges}</span>}
                {changes.map((x) => (
                  <div key={x.key} className="or-enter" style={{ ['--i' as string]: x.i, display: 'grid', gridTemplateColumns: '14px minmax(0, 1fr)', gap: 'var(--space-3)', alignItems: 'baseline', padding: 'var(--space-3) 0', borderBottom: '1px solid var(--line)' }}>
                    <or.StatusDot status={x.status} />
                    <span style={{ fontSize: 14, lineHeight: '21px', color: 'var(--ink-2)' }}><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{x.key}</span> {x.text}</span>
                  </div>
                ))}
              </div>
            </div>
          </section>
        )}
      </Main>

      {panel && (
        <>
          <div className="or-fade" onClick={() => openPanel(null)} aria-hidden="true" style={{ position: 'fixed', inset: 0, zIndex: 40, background: 'rgba(10, 11, 13, 0.45)' }} />
          {/* biome-ignore lint: the Sheet's own close button carries no handler: its click is read here */}
          <div onClick={closeFromSheet} className="orc-panel" style={{ width: panelW }}>
            <or.Sheet eyebrow={panelEyebrow} title={panelTitle} width={panelW}>
              {panel === 'run' && <RunPanel detail={c} view={job.view} onStart={job.start} onStop={job.stop} onHide={() => openPanel(null)} />}
              {panel === 'edit' && (
                <CaseForm
                  path={`cases/${role}/${name}.yaml`}
                  onSaved={() => {
                    qc.invalidateQueries({ queryKey: ['case', role, name] })
                    qc.invalidateQueries({ queryKey: ['cases'] })
                  }}
                />
              )}
              {panel === 'judge' && <JudgePanel benchmark={benchmark} queue={queue.data} />}
            </or.Sheet>
          </div>
        </>
      )}
    </div>
  )
}
