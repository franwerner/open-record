import { useQuery } from '@tanstack/react-query'
import { useMemo, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { ago, money, usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { type CaseRow, fetchCases, type Status } from '@/lib/api'
import { useTilt } from '@/shell/cursor'
import { Header, Main } from '@/shell/Shell'
import './cases.css'

// Cases: what is wrong right now, and what changed (evals/ui/design/Cases.dc.html), from GET /api/cases.

const words = {
  es: {
    search: 'Buscar un caso', overview: 'Resumen', eyebrow: (n: number, last: string) => `${n} CASOS · ÚLTIMA CORRIDA ${last.toUpperCase()}`,
    h1a: (n: number) => `${n} fallan.`, h1b: (n: number) => `${n} inestables.`,
    lede: (p: number, nv: number, c: string, r: number) => `${p} pasan y ${nv} nunca corrieron. ${c} en las últimas ${r} corridas.`,
    openFirst: 'Abrir', fieldCaption: 'rol × corridas · altura = trials aprobados · pasá el mouse para inclinarlo',
    filters: 'Filtros', failing: 'Fallan', unstable: 'Inestables', never: 'Nunca corrieron', spend: 'Costo · 2 días', spendNote: (d: string) => `precio de API · ${d}`,
    cases: 'Casos', titleAll: 'Primero lo que está mal', titleFailing: 'Los que fallan', titleUnstable: 'Los inestables', titleNever: 'Los que nunca corrieron', clear: 'Quitar filtro',
    colStatus: 'estado', colCase: 'caso', colRuns: 'corridas', colTrials: 'trials · pass^k', colAgent: 'agente', colCost: 'costo', colWhen: 'cuándo',
    words: { failing: 'falla', unstable: 'inestable', passing: 'pasa', never: 'sin correr' },
    summary: (p: number, n: number) => `${p} de ${n} pasan`, bits: { failing: 'fallan', unstable: 'inestables', never: 'sin correr' },
    showPass: (n: number) => `Mostrar los ${n} que pasan`, hidePass: 'Ocultar los que pasan', loading: 'Cargando…', failed: 'No se pudieron leer los casos: ',
    noMatch: 'Ningún caso coincide con la búsqueda.',
  },
  en: {
    search: 'Search a case', overview: 'Overview', eyebrow: (n: number, last: string) => `${n} CASES · LAST RUN ${last.toUpperCase()}`,
    h1a: (n: number) => `${n} failing.`, h1b: (n: number) => `${n} unstable.`,
    lede: (p: number, nv: number, c: string, r: number) => `${p} passing and ${nv} never ran. ${c} over the last ${r} runs.`,
    openFirst: 'Open', fieldCaption: 'role × runs · height = trials passed · hover to tilt it',
    filters: 'Filters', failing: 'Failing', unstable: 'Unstable', never: 'Never ran', spend: 'Spend · 2 days', spendNote: (d: string) => `API-priced · ${d}`,
    cases: 'Cases', titleAll: 'What is wrong first', titleFailing: 'Failing', titleUnstable: 'Unstable', titleNever: 'Never ran', clear: 'Clear filter',
    colStatus: 'status', colCase: 'case', colRuns: 'runs', colTrials: 'trials · pass^k', colAgent: 'agent', colCost: 'cost', colWhen: 'when',
    words: { failing: 'failing', unstable: 'unstable', passing: 'passing', never: 'never ran' },
    summary: (p: number, n: number) => `${p} of ${n} passing`, bits: { failing: 'failing', unstable: 'unstable', never: 'never ran' },
    showPass: (n: number) => `Show the ${n} passing`, hidePass: 'Hide passing', loading: 'Loading…', failed: 'The cases could not be read: ',
    noMatch: 'No case matches the search.',
  },
}

type Filter = 'all' | 'failing' | 'unstable' | 'never'
const ROLES = ['conversational', 'worker', 'guard', 'orchestrator']
const rank: Record<Status, number> = { failing: 0, unstable: 1, never: 2, passing: 3 }
const colorOf: Record<Status, string> = { failing: 'var(--status-failed)', unstable: 'var(--status-unstable)', passing: 'var(--status-passed)', never: 'var(--ink-faint)' }
// The design system's words for a status: a case is failing, a run failed.
const caseStatus: Record<Status, string> = { failing: 'failing', unstable: 'unstable', passing: 'passing', never: 'never-ran' }
const runStatus: Record<string, string> = { failing: 'failed', unstable: 'unstable', passing: 'passed' }

// The description opens with the case's name ("draft-review: …"), which the row shows already.
const describe = (c: CaseRow) => c.description.replace(new RegExp(`^${c.name}:\\s*`), '')
const shortModel = (m: string) => m.replace(/^claude-/, '')
const day = (iso: string) => iso.slice(0, 10)

export function Cases() {
  const t = useT(words)
  const { lang } = usePrefs()
  const { data, error, isPending } = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const [params, setParams] = useSearchParams()
  const filter = (params.get('filter') as Filter) || 'all'
  const setFilter = (f: Filter) => setParams(f === 'all' ? {} : { filter: f })
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const field = useRef<HTMLDivElement>(null)
  useTilt(field)

  const all = data ?? []
  const n = (s: Status) => all.filter((c) => c.status === s).length
  const runs = useMemo(() => all.flatMap((c) => c.trend.map((p) => ({ ...p, case: c }))), [all])
  const lastRun = runs.reduce<string | null>((a, r) => (!a || r.date > a ? r.date : a), null)
  const totalCost = runs.reduce((s, r) => s + (r.cost_usd ?? 0), 0)
  // Spend of the last two days that had runs, one bar each.
  const days = [...new Set(runs.map((r) => day(r.date)))].sort().slice(-2)
  const perDay = days.map((d) => runs.filter((r) => day(r.date) === d).reduce((s, r) => s + (r.cost_usd ?? 0), 0))
  const dayLabel = days.map((d) => new Date(`${d}T12:00:00Z`).toLocaleDateString(lang, { day: 'numeric', month: 'short' })).join(' · ')
  const firstFailing = [...all].sort((a, b) => rank[a.status] - rank[b.status] || a.name.localeCompare(b.name))[0]

  const matches = (c: CaseRow) =>
    (filter === 'all' || c.status === filter) && (!query || `${c.role}/${c.name} ${c.description}`.toLowerCase().includes(query.toLowerCase()))
  const roles = [...ROLES, ...[...new Set(all.map((c) => c.role))].filter((r) => !ROLES.includes(r)).sort()]
  let rowI = 10
  const groups = roles.flatMap((role, gi) => {
    const list = all.filter((c) => c.role === role).sort((a, b) => rank[a.status] - rank[b.status] || a.name.localeCompare(b.name))
    const bad = list.filter((c) => c.status !== 'passing' && matches(c))
    const good = filter === 'all' ? list.filter((c) => c.status === 'passing' && matches(c)) : []
    if (!bad.length && !good.length) return []
    const isOpen = !!open[role] || (!!query && !bad.length)
    const bits = (['failing', 'unstable', 'never'] as const).flatMap((s) => {
      const k = list.filter((c) => c.status === s).length
      return k ? [`${k} ${t.bits[s]}`] : []
    })
    return [{ i: 6 + gi, role, list, rows: bad.concat(isOpen ? good : []).map((c) => ({ c, i: rowI++ })), good, isOpen, bits }]
  })

  if (isPending) return (<><Header /><Main><p className="body or-muted">{t.loading}</p></Main></>)
  if (error) return (<><Header /><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.failed}{error.message}</p></Main></>)

  const stats = [
    { i: 2, status: 'failing', label: t.failing, value: String(n('failing')), f: 'failing' as Filter },
    { i: 3, status: 'unstable', label: t.unstable, value: String(n('unstable')), f: 'unstable' as Filter },
    { i: 4, status: 'never-ran', label: t.never, value: String(n('never')), f: 'never' as Filter },
  ]
  const titles = { all: t.titleAll, failing: t.titleFailing, unstable: t.titleUnstable, never: t.titleNever }

  return (
    <>
      <Header>
        <label className="orc-chip" data-cur="act" style={{ minWidth: 240 }}>
          <or.Icon name="search" size={14} />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t.search}
            aria-label={t.search}
            style={{ flex: 1, border: 0, background: 'transparent', color: 'var(--ink)', font: 'inherit', outline: 'none' }}
          />
          <kbd className="or-kbd">/</kbd>
        </label>
      </Header>
      <Main>
        <section aria-label={t.overview} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', display: 'grid', gridTemplateColumns: 'minmax(0, 1fr) minmax(0, 1.05fr)', gap: 'var(--space-6)', alignItems: 'center', padding: 'var(--space-10) var(--space-8) var(--space-8) var(--space-12)' }}>
          <or.ParticleField density={1} />
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-5)', minWidth: 0 }}>
            <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{t.eyebrow(all.length, ago(lastRun, lang))}</span>
            <h1 style={{ margin: 0, fontSize: 64, lineHeight: '68px', fontWeight: 300, letterSpacing: '-0.025em', color: 'var(--ink)' }}>
              <span style={{ display: 'block' }}>{t.h1a(n('failing'))}</span>
              <span style={{ display: 'block', color: 'var(--ink-muted)' }}>{t.h1b(n('unstable'))}</span>
            </h1>
            <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)', maxWidth: 440 }}>{t.lede(n('passing'), n('never'), money(totalCost, lang), runs.length)}</p>
            {firstFailing && firstFailing.status !== 'passing' && (
              <div style={{ display: 'flex', gap: 'var(--space-3)', flexWrap: 'wrap', alignItems: 'center' }}>
                <Link to={`/cases/${firstFailing.role}/${firstFailing.name}`} className="orc-btn" data-cur="open" style={{ border: '1px solid var(--line-strong)', color: 'var(--ink)' }}>
                  {t.openFirst} <span className="or-mono" style={{ fontSize: 13, color: 'var(--ink-muted)' }}>{firstFailing.name}</span>
                </Link>
              </div>
            )}
          </div>
          <div className="orc-tilt" ref={field} data-cur="act" style={{ position: 'relative', minWidth: 0 }}>
            <div className="orc-tilt-in">
              <or.CaseField
                bare
                rows={roles.map((role) => ({
                  role,
                  cells: runs.filter((r) => r.case.role === role).sort((a, b) => a.date.localeCompare(b.date)).map((r) => ({ rate: r.rate ?? 0, status: runStatus[r.status] })),
                }))}
                width={560} height={290} cell={16} originX={170} originY={92} maxHeight={72}
                caption={t.fieldCaption}
                style={{ width: '100%' }}
              />
            </div>
          </div>
        </section>

        <section aria-label={t.filters} style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 'var(--space-4)' }}>
          {stats.map((s) => (
            <div key={s.f} className="or-enter" data-cur="act" style={{ ['--i' as string]: s.i, display: 'grid' }}>
              <or.StatCard status={s.status} label={s.label} value={s.value} asButton selected={filter === s.f} onClick={() => setFilter(filter === s.f ? 'all' : s.f)} />
            </div>
          ))}
          <div className="or-enter" style={{ ['--i' as string]: 5, display: 'grid' }}>
            <or.StatCard status={null} label={t.spend} value={money(perDay.reduce((a, b) => a + b, 0), lang)} note={t.spendNote(dayLabel)} spark={perDay} bars />
          </div>
        </section>

        <section aria-label={t.cases} style={{ display: 'flex', flexDirection: 'column' }}>
          <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 'var(--space-4)', flexWrap: 'wrap', padding: '0 16px 8px' }}>
            <h2 style={{ margin: 0, fontSize: 28, lineHeight: '34px', fontWeight: 300, letterSpacing: '-0.01em' }}>{titles[filter] ?? t.titleAll}</h2>
            {filter !== 'all' && (
              <button type="button" className="orc-chip" data-cur="act" onClick={() => setFilter('all')}>
                <or.Icon name="x" size={14} />{t.clear}
              </button>
            )}
          </div>
          <div className="or-mono-xs" role="row" style={{ display: 'grid', gridTemplateColumns: '118px minmax(0,1fr) 120px 150px 170px 72px 84px', gap: 16, padding: '8px 16px', color: 'var(--ink-faint)' }}>
            <span>{t.colStatus}</span><span>{t.colCase}</span><span>{t.colRuns}</span><span>{t.colTrials}</span><span>{t.colAgent}</span>
            <span style={{ textAlign: 'right' }}>{t.colCost}</span><span style={{ textAlign: 'right' }}>{t.colWhen}</span>
          </div>
          {groups.length === 0 && <p className="body or-muted" style={{ padding: 16 }}>{t.noMatch}</p>}
          {groups.map((g) => (
            <div key={g.role} className="or-enter" style={{ ['--i' as string]: g.i, display: 'flex', flexDirection: 'column' }}>
              <div className="orc-grp">
                <span className="or-mono" style={{ fontSize: 14, fontWeight: 500 }}>{g.role}</span>
                <span style={{ fontSize: 13, color: 'var(--ink-muted)' }}>{t.summary(g.list.filter((c) => c.status === 'passing').length, g.list.length)}</span>
                <span style={{ flex: 1, height: 1, background: 'var(--line)' }} />
                <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{g.bits.join(' · ')}</span>
              </div>
              {g.rows.map(({ c, i }) => {
                const l = c.last
                return (
                  <Link key={c.name} to={`/cases/${c.role}/${c.name}`} className="orc-row or-enter" data-cur="open" style={{ ['--i' as string]: i, ['--orc-c' as string]: colorOf[c.status] }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontSize: 13, color: colorOf[c.status] }}>
                      <or.StatusDot status={caseStatus[c.status]} />{t.words[c.status]}
                    </span>
                    <span className="orc-name">
                      <span className="or-mono" style={{ fontWeight: 500, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{c.name}</span>
                      <span className="orc-desc" title={c.error ?? describe(c)} style={c.error ? { color: 'var(--status-failed)' } : undefined}>{c.error ?? describe(c)}</span>
                    </span>
                    <span><or.RunStrip runs={c.trend.map((p) => runStatus[p.status])} max={6} /></span>
                    <span>
                      {l && l.trials != null ? (
                        <or.PassBar passed={l.trials_passed} total={l.trials} powk={l.passk_of ? (l.passk_got ?? 0) / l.passk_of : null} />
                      ) : l && l.passk_of ? (
                        <or.PassBar passed={l.passk_got} total={l.passk_of} powk={(l.passk_got ?? 0) / l.passk_of} />
                      ) : (
                        <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>—</span>
                      )}
                    </span>
                    <span>{l && l.agent_model ? <or.ModelChip model={shortModel(l.agent_model)} effort={l.agent_effort} /> : null}</span>
                    <span className="or-mono-num" style={{ textAlign: 'right' }}>{money(l?.cost_usd, lang)}</span>
                    <span className="or-mono-xs" style={{ textAlign: 'right', color: 'var(--ink-muted)' }}>{l ? ago(l.date, lang) : '—'}</span>
                  </Link>
                )
              })}
              {g.good.length > 0 && !query && (
                <button type="button" className="orc-more" data-cur="act" aria-expanded={g.isOpen} onClick={() => setOpen({ ...open, [g.role]: !open[g.role] })}>
                  <or.Icon name={g.isOpen ? 'chevronDown' : 'chevronRight'} size={14} />
                  {g.isOpen ? t.hidePass : t.showPass(g.good.length)}
                </button>
              )}
            </div>
          ))}
        </section>
      </Main>
    </>
  )
}
