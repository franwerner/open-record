import { useQueries, useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'
import { ago, usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { fetchCases, fetchJobs, type Run } from '@/lib/api'
import { Header, Main } from '@/shell/Shell'
import { dayLong, dayShort, int, usd, utcDay, utcHour, timeOf } from './activity/format'
import { LiveJob } from './activity/LiveJob'
import { caseRunsKey, fetchCaseRuns, resultOf } from './activity/runs'
import { words } from './activity/words'
import './activity.css'

// Activity: what runs and what ran (evals/ui/design/Activity.dc.html). What runs: the jobs the UI started
// (GET /api/jobs, each followed live). What ran: every stored run of every case, recorded or kept only, newest
// first, merged from GET /api/cases/{role}/{name}/runs (no route lists them across cases).

type Filter = 'all' | 'rec' | 'kept'
const PAGE = 24
const colorOf = { passed: 'var(--status-passed)', failed: 'var(--status-failed)', unstable: 'var(--status-unstable)', unknown: 'var(--ink-faint)' }
const shortModel = (m: string) => m.replace(/^claude-/, '')
const pad = (n: number) => String(n).padStart(2, '0')

export function Activity() {
  const t = useT(words)
  const { lang } = usePrefs()
  const [filter, setFilter] = useState<Filter>('all')
  const [limit, setLimit] = useState(PAGE)

  const cases = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const jobs = useQuery({ queryKey: ['jobs'], queryFn: fetchJobs, refetchInterval: (q) => (q.state.data?.some((j) => j.state === 'running') ? 2000 : 10000) })
  const perCase = useQueries({
    queries: (cases.data ?? []).map((c) => ({ queryKey: caseRunsKey(c), queryFn: () => fetchCaseRuns(c.role, c.name) })),
    combine: (rs) => ({ runs: rs.flatMap((r) => r.data ?? []), pending: rs.some((r) => r.isPending), error: rs.find((r) => r.error)?.error ?? null }),
  })

  const runs = useMemo(() => [...perCase.runs].sort((a, b) => b.date.localeCompare(a.date) || b.id - a.id), [perCase.runs])
  const running = (jobs.data ?? []).filter((j) => j.state === 'running')
  const finished = (jobs.data ?? []).filter((j) => j.state !== 'running')

  if (cases.isPending || (cases.data?.length && perCase.pending)) return (<><Header><Title t={t.title} /></Header><Main><p className="body or-muted">{t.loading}</p></Main></>)
  const error = cases.error ?? perCase.error
  if (error) return (<><Header><Title t={t.title} /></Header><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.failed}{error.message}</p></Main></>)

  const recorded = runs.filter((r) => r.recorded).length
  const kept = runs.length - recorded
  const days = [...new Set(runs.map((r) => utcDay(r.date)))].sort()
  const cost = runs.reduce((s, r) => s + (r.cost_usd ?? 0), 0)
  const span = days.length === 0 ? '' : days.length === 1 ? dayShort(lang, days[0]) : days.length === 2 ? days.map((d) => dayShort(lang, d)).join(t.and) : dayShort(lang, days[0]) + t.range + dayShort(lang, days[days.length - 1])
  const eyebrow = [span.toUpperCase(), t.allCases].filter(Boolean).join(' · ')

  // Runs per hour of the last day that had runs.
  const lastDay = days[days.length - 1]
  const hourCount = Array.from({ length: 24 }, (_, h) => runs.filter((r) => utcDay(r.date) === lastDay && utcHour(r.date) === h).length)
  const maxH = Math.max(1, ...hourCount)
  const peakH = hourCount.indexOf(Math.max(...hourCount))

  const list = runs.filter((r) => filter === 'all' || (filter === 'rec' ? r.recorded : !r.recorded))
  const shown = list.slice(0, limit)
  const order: string[] = []
  const byDay: Record<string, Run[]> = {}
  for (const r of shown) {
    const d = utcDay(r.date)
    if (!byDay[d]) {
      byDay[d] = []
      order.push(d)
    }
    byDay[d].push(r)
  }
  let ri = 6
  const tabs: { v: Filter; label: string }[] = [
    { v: 'all', label: `${t.tAll} · ${int(lang, runs.length)}` },
    { v: 'rec', label: `${t.tRec} · ${int(lang, recorded)}` },
    { v: 'kept', label: `${t.tKept} · ${int(lang, kept)}` },
  ]
  const pick = (v: Filter) => {
    setFilter(v)
    setLimit(PAGE)
  }

  return (
    <>
      <Header><Title t={t.title} /></Header>
      <Main>
        <div className="orc-activity" style={{ display: 'contents' }}>
          <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', display: 'grid', gridTemplateColumns: 'minmax(0, 1.1fr) minmax(0, 1fr)', gap: 'var(--space-8)', alignItems: 'end', padding: 'var(--space-10) var(--space-10) var(--space-10) var(--space-12)' }}>
            <or.ParticleField density={0.6} />
            <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', minWidth: 0 }}>
              <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{eyebrow}</span>
              <h1 style={{ margin: 0, fontSize: 56, lineHeight: '62px', fontWeight: 300, letterSpacing: '-0.025em', color: 'var(--ink)' }}>
                <span style={{ display: 'block' }}>{t.h1a(int(lang, runs.length), days.length)}</span>
                <span style={{ display: 'block', color: 'var(--ink-muted)' }}>{t.h1b(usd(lang, cost))}</span>
              </h1>
              <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)', maxWidth: 520 }}>{t.lede(int(lang, recorded), int(lang, kept))}</p>
            </div>
            {lastDay && (
              <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-2)', minWidth: 0 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
                  <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.perHour(dayShort(lang, lastDay))}</span>
                  <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.peak(pad(peakH), pad(peakH + 1))}</span>
                </div>
                <div className="orc-hbar" role="img" aria-label={t.perHour(dayShort(lang, lastDay))}>
                  {hourCount.map((n, h) => (
                    <span key={h} title={t.hourTitle(pad(h), int(lang, n))} style={{ ['--i' as string]: h, height: `${Math.max(2, (n / maxH) * 96)}px` }} />
                  ))}
                </div>
                <div className="or-mono-xs" style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--ink-faint)' }}>
                  <span>00</span><span>06</span><span>12</span><span>18</span><span>23</span>
                </div>
              </div>
            )}
          </section>

          <section aria-label={t.now} className="or-enter" style={{ ['--i' as string]: 2, display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
            <div style={{ display: 'flex', alignItems: 'baseline', gap: 'var(--space-3)' }}><h2 className="orc-h2">{t.now}</h2></div>
            {running.map((j) => <LiveJob key={j.id} job={j} t={t} />)}
            {running.length === 0 && (
              <div className="orc-live" style={{ gridTemplateColumns: 'minmax(0, 1fr)' }}><span style={{ fontSize: 14, color: 'var(--ink-muted)' }}>{t.nothing}</span></div>
            )}
            {finished.length > 0 && (
              <div style={{ display: 'flex', flexDirection: 'column' }}>
                <span className="or-mono-xs" style={{ color: 'var(--ink-faint)', padding: '8px 14px' }}>{t.finished}</span>
                {finished.map((j) => {
                  const [role, name] = j.case.split('/')
                  const tone = j.state === 'done' ? 'var(--status-passed)' : j.state === 'failed' ? 'var(--status-failed)' : 'var(--ink-faint)'
                  return (
                    <Link key={j.id} to={`/cases/${role}/${name}`} className="orc-job" data-cur="open">
                      <span className="or-mono-sm" style={{ color: 'var(--ink-muted)' }}>{ago(j.started, lang)}</span>
                      <span className="or-mono-sm" style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{j.case}</span>
                      <span style={{ fontSize: 13, color: tone }}>{t.jobState[j.state] ?? j.state}</span>
                      <span className="or-mono-xs" style={{ color: 'var(--ink-muted)', textAlign: 'right' }}>
                        {j.run != null ? t.storedRun(String(j.run)) : j.exit_code != null && j.exit_code !== 0 ? t.exitCode(String(j.exit_code)) : '—'}
                      </span>
                    </Link>
                  )
                })}
              </div>
            )}
          </section>

          <section aria-label={t.history} className="or-enter" style={{ ['--i' as string]: 3, display: 'flex', flexDirection: 'column' }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--space-3)', flexWrap: 'wrap', paddingBottom: 'var(--space-2)' }}>
              <h2 className="orc-h2">{t.history}</h2>
              <div className="orc-tab" role="group" aria-label={t.filterLabel}>
                {tabs.map((b) => (
                  <button key={b.v} type="button" data-cur="act" aria-pressed={filter === b.v} onClick={() => pick(b.v)}>{b.label}</button>
                ))}
              </div>
            </div>
            {list.length === 0 && <p className="body or-muted" style={{ padding: 14 }}>{t.noRuns}</p>}
            {order.map((d) => {
              const all = list.filter((r) => utcDay(r.date) === d)
              const dayCost = all.reduce((s, r) => s + (r.cost_usd ?? 0), 0)
              return (
                <div key={d} style={{ display: 'contents' }}>
                  <div className="orc-day">
                    <span style={{ fontSize: 15, fontWeight: 500 }}>{dayLong(lang, d)}</span>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.dayMeta(int(lang, all.length), usd(lang, dayCost))}</span>
                  </div>
                  {byDay[d].map((r) => {
                    const res = resultOf(r)
                    const [role, name] = r.benchmark.split('/')
                    return (
                      <Link key={r.id} to={`/cases/${role}/${name}`} className={`orc-run or-enter${r.recorded ? '' : ' is-kept'}`} data-cur="open" style={{ ['--i' as string]: ri++ }}>
                        <span className="or-mono-sm" style={{ color: 'var(--ink-muted)' }}>{timeOf(lang, r.date)}</span>
                        <span className="or-mono-sm" style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{r.benchmark}</span>
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 13, color: colorOf[res.status] }}>
                          <or.StatusDot status={res.status} />
                          {res.total != null && res.passed != null ? t.of(int(lang, res.passed), int(lang, res.total)) : '—'}
                        </span>
                        <span className="or-mono-xs" style={{ color: r.recorded ? 'var(--ink)' : 'var(--ink-faint)' }}>{r.recorded ? t.rec : t.kept}</span>
                        <span>{r.agent_model ? <or.ModelChip model={shortModel(r.agent_model)} effort={r.agent_effort} /> : <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>—</span>}</span>
                        <span className="or-mono-num" style={{ textAlign: 'right' }}>{usd(lang, r.cost_usd)}</span>
                      </Link>
                    )
                  })}
                </div>
              )
            })}
            {list.length > limit && (
              <button type="button" className="orc-chip" data-cur="act" onClick={() => setLimit(limit + PAGE)} style={{ alignSelf: 'flex-start', marginTop: 'var(--space-4)' }}>
                {t.more(int(lang, Math.min(PAGE, list.length - limit)))}
              </button>
            )}
          </section>
        </div>
      </Main>
    </>
  )
}

function Title({ t }: { t: string }) {
  return <span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t}</span>
}
