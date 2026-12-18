import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { type Lang, usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { Header, Main } from '@/shell/Shell'
import { type BenchmarkRun, fetchBenchmarks } from './benchmarks/api'
import './benchmarks.css'

// Benchmarks: the runs of the tools of evals/tools/ (evals/ui/design/Benchmarks.dc.html), from GET /api/benchmarks.

const words = {
  es: {
    title: 'Benchmarks', summary: 'Resumen de los benchmarks',
    eyebrow: 'SIN AGENTE · SE CORREN A MANO · EVALS/TOOLS',
    h1a: (n: number, flows: string) => `${n} ${n === 1 ? 'medición' : 'mediciones'} de ${flows}.`,
    h1b: (tools: number, fixtures: number) => `${tools} ${tools === 1 ? 'herramienta' : 'herramientas'}, ${fixtures} ${fixtures === 1 ? 'fixture' : 'fixtures'}.`,
    lede: 'Miden las piezas por dentro, sin un agente de por medio: cómo partir los records, qué sirve search, si eso alcanza para encontrar el record y qué entrega impact. Cada corrida queda en fixtures/<fixture>/benchmarks/.',
    tools: 'Herramientas', history: 'Corridas', fixtureLabel: 'Fixture', all: 'todas',
    compareNote: 'Dos corridas se comparan solo si comparten el conjunto de consultas y la regla de servido: abrí una fila para verlos.',
    mTool: 'comando', mVersion: 'versión', mRule: 'regla de servido', mQueries: 'consultas (fingerprint)', mReport: 'reporte',
    titleAll: 'Todas las corridas', titleOne: (t: string) => `Corridas de ${t}`,
    runs: (n: number, f: string) => `${n} ${n === 1 ? 'corrida' : 'corridas'} · ${f}`, retired: 'retirada', active: 'activa',
    desc: {
      embedbench: 'Cómo partir los records para encontrarlos: entero, en partes o con contexto.',
      reviewbench: 'Si lo que sirve search alcanza para que un revisor encuentre el record.',
      impactbench: 'Qué records que gobiernan una tarea entrega impact, y cuántos suma search.',
      sessionbench: 'Sesiones reales buscando el record. Hoy es el caso find-what-governs.',
    } as Record<string, string>,
    big: { embedbench: 'R@3 en partes', reviewbench: 'sirve el record buscado', impactbench: 'de los records que gobiernan', sessionbench: 'sesiones que lo encontraron' } as Record<string, string>,
    bigOf: (metric: string, fixture: string, day: string) => `${metric} · ${fixture}, ${day}`,
    noHeadline: 'sin titular en el README', noRuns: 'No hay corridas en evals/fixtures/*/benchmarks/.',
    loading: 'Cargando…', failed: 'No se pudieron leer los benchmarks: ',
  },
  en: {
    title: 'Benchmarks', summary: 'Benchmarks summary',
    eyebrow: 'NO AGENT · RUN BY HAND · EVALS/TOOLS',
    h1a: (n: number, flows: string) => `${n} ${n === 1 ? 'measurement' : 'measurements'} of ${flows}.`,
    h1b: (tools: number, fixtures: number) => `${tools} ${tools === 1 ? 'tool' : 'tools'}, ${fixtures} ${fixtures === 1 ? 'fixture' : 'fixtures'}.`,
    lede: 'They measure the parts from the inside, with no agent: how to chunk records, what search serves, whether that is enough to find the record, and what impact hands over. Each run is kept in fixtures/<fixture>/benchmarks/.',
    tools: 'Tools', history: 'Runs', fixtureLabel: 'Fixture', all: 'all',
    compareNote: 'Two runs compare only when they share the query set and the serving rule: open a row to see them.',
    mTool: 'command', mVersion: 'version', mRule: 'serving rule', mQueries: 'queries (fingerprint)', mReport: 'report',
    titleAll: 'Every run', titleOne: (t: string) => `Runs of ${t}`,
    runs: (n: number, f: string) => `${n} ${n === 1 ? 'run' : 'runs'} · ${f}`, retired: 'retired', active: 'active',
    desc: {
      embedbench: 'How to chunk records to find them: whole, in parts, or with context.',
      reviewbench: 'Whether what search serves is enough for a reviewer to find the record.',
      impactbench: 'Which governing records impact hands over for a task, and how many search adds.',
      sessionbench: 'Real sessions looking for the record. Now the find-what-governs case.',
    } as Record<string, string>,
    big: { embedbench: 'R@3 with parts', reviewbench: 'target served', impactbench: 'of the governing records', sessionbench: 'sessions that found it' } as Record<string, string>,
    bigOf: (metric: string, fixture: string, day: string) => `${metric} · ${fixture}, ${day}`,
    noHeadline: 'no headline in the README', noRuns: 'There are no runs under evals/fixtures/*/benchmarks/.',
    loading: 'Loading…', failed: 'The benchmarks could not be read: ',
  },
}

// The tools in the design's order; any other tool a run names goes after them.
const ORDER = ['embedbench', 'reviewbench', 'impactbench', 'sessionbench']
// The tools no longer in evals/tools/ (evals/tools/benchhistory: their runs are still read).
const RETIRED = new Set(['impactbench', 'sessionbench'])

// A tool's big number is only what a headline states plainly: the pattern finds it, the kind formats it.
type Big = { re: RegExp; kind: 'ratio' | 'percent' }
const BIG: Record<string, Big> = {
  embedbench: { re: /parts R@3 (\d+(?:\.\d+)?)|R@3 [^;]*?\bparts (\d+(?:\.\d+)?)/, kind: 'ratio' },
  reviewbench: { re: /target served (\d+(?:\.\d+)?)%/, kind: 'percent' },
  impactbench: { re: /together (\d+(?:\.\d+)?)% of governs/, kind: 'percent' },
  sessionbench: { re: /target found (\d+(?:\.\d+)?)%/, kind: 'percent' },
}

const locale = (lang: Lang) => (lang === 'es' ? 'es-AR' : 'en-US')
const fmtDay = (iso: string, lang: Lang, year = true) =>
  new Date(iso).toLocaleDateString(locale(lang), year ? { day: 'numeric', month: 'short', year: 'numeric' } : { day: 'numeric', month: 'short' })
const fmtBig = (value: number, kind: Big['kind'], lang: Lang) =>
  kind === 'percent'
    ? new Intl.NumberFormat(locale(lang), { style: 'percent', maximumFractionDigits: 1 }).format(value / 100)
    : new Intl.NumberFormat(locale(lang), { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(value)

// bigOf is the newest run of a tool whose headline states its number (runs come newest first).
function bigOf(base: string, runs: BenchmarkRun[]) {
  const big = BIG[base]
  if (!big) return null
  for (const r of runs) {
    const m = big.re.exec(r.headline)
    const n = m && (m[1] ?? m[2])
    if (n) return { run: r, value: Number(n), kind: big.kind }
  }
  return null
}

const unique = (xs: string[]) => [...new Set(xs)]

export function Benchmarks() {
  const t = useT(words)
  const { lang } = usePrefs()
  const { data, error, isPending } = useQuery({ queryKey: ['benchmarks'], queryFn: fetchBenchmarks })
  const [tool, setTool] = useState('all')
  const [fixture, setFixture] = useState('all')
  const [openRow, setOpenRow] = useState<string | null>(null)

  if (isPending) return (<><Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header><Main><p className="body or-muted">{t.loading}</p></Main></>)
  if (error) return (<><Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.failed}{error.message}</p></Main></>)

  const runs = data
  const bases = [...ORDER.filter((k) => runs.some((r) => r.base === k)), ...unique(runs.map((r) => r.base)).filter((k) => !ORDER.includes(k)).sort()]
  const allFixtures = unique(runs.map((r) => r.fixture)).sort()
  const flows = new Intl.ListFormat(locale(lang), { type: 'conjunction' }).format(unique(runs.map((r) => r.flow)).sort().reverse())

  const tools = bases.map((k, i) => {
    const mine = runs.filter((r) => r.base === k)
    const big = bigOf(k, mine)
    return {
      i: 2 + i, name: k, big, desc: t.desc[k] ?? '', retired: RETIRED.has(k),
      runs: t.runs(mine.length, unique(mine.map((r) => r.fixture)).join(', ')),
    }
  })
  const list = runs.filter((r) => (tool === 'all' || r.base === tool) && (fixture === 'all' || r.fixture === fixture))
  const pickTool = (k: string) => { setTool(tool === k ? 'all' : k); setOpenRow(null) }
  const pickFixture = (f: string) => { setFixture(f); setOpenRow(null) }

  return (
    <>
      <Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header>
      <Main>
        <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', padding: 'var(--space-10) var(--space-10) var(--space-10) var(--space-12)' }}>
          <or.ParticleField density={0.6} />
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', maxWidth: 760 }}>
            <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{t.eyebrow}</span>
            <h1 style={{ margin: 0, fontSize: 56, lineHeight: '62px', fontWeight: 300, letterSpacing: '-0.025em', color: 'var(--ink)' }}>
              <span style={{ display: 'block' }}>{t.h1a(runs.length, flows)}</span>
              <span style={{ display: 'block', color: 'var(--ink-muted)' }}>{t.h1b(bases.length, allFixtures.length)}</span>
            </h1>
            <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)' }}>{t.lede}</p>
          </div>
        </section>

        <section aria-label={t.tools} style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 'var(--space-4)' }}>
          {tools.map((k) => (
            <button key={k.name} type="button" className="orc-tool or-enter" data-cur="act" aria-pressed={tool === k.name} onClick={() => pickTool(k.name)} style={{ ['--i' as string]: k.i }}>
              <span style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 8 }}>
                <span className="or-mono-sm" style={{ fontWeight: 500 }}>{k.name}</span>
                <span className="or-mono-xs" style={{ color: k.retired ? 'var(--ink-faint)' : 'var(--status-passed)' }}>{k.retired ? t.retired : t.active}</span>
              </span>
              {k.big && (
                <>
                  <span className="orc-big">{fmtBig(k.big.value, k.big.kind, lang)}</span>
                  <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.bigOf(t.big[k.name], k.big.run.fixture, fmtDay(k.big.run.date, lang, false))}</span>
                </>
              )}
              <span style={{ fontSize: 13, lineHeight: '19px', color: 'var(--ink-2)' }}>{k.desc}</span>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{k.runs}</span>
            </button>
          ))}
        </section>

        <section aria-label={t.history} className="or-enter" style={{ ['--i' as string]: 6, display: 'flex', flexDirection: 'column' }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 'var(--space-3)', flexWrap: 'wrap', paddingBottom: 'var(--space-2)' }}>
            <h2 className="orc-h2">{tool === 'all' ? t.titleAll : t.titleOne(tool)}</h2>
            <div className="orc-tab" role="group" aria-label={t.fixtureLabel}>
              {['all', ...allFixtures].map((f) => (
                <button key={f} type="button" data-cur="act" aria-pressed={fixture === f} onClick={() => pickFixture(f)}>{f === 'all' ? t.all : f}</button>
              ))}
            </div>
          </div>
          <span className="or-mono-xs" style={{ color: 'var(--ink-faint)', padding: '0 14px 8px' }}>{t.compareNote}</span>
          {runs.length === 0 && <p className="body or-muted" style={{ padding: 14 }}>{t.noRuns}</p>}
          {list.map((r, i) => {
            const isOpen = openRow === r.report
            return (
              <div key={r.report} style={{ display: 'contents' }}>
                <button type="button" className={`orc-br or-enter${isOpen ? ' is-open' : ''}`} data-cur="act" onClick={() => setOpenRow(isOpen ? null : r.report)} aria-expanded={isOpen} style={{ ['--i' as string]: 7 + i }}>
                  <span className="or-mono-sm" style={{ color: 'var(--ink-muted)' }}>{fmtDay(r.date, lang)}</span>
                  <span style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                    <span className="or-mono-sm" style={{ fontWeight: 500 }}>{r.base}</span>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{r.fixture}</span>
                  </span>
                  <span style={{ fontSize: 14, lineHeight: '21px', color: r.headline ? 'var(--ink-2)' : 'var(--ink-faint)' }}>{r.headline || t.noHeadline}</span>
                  <or.Icon name={isOpen ? 'chevronDown' : 'chevronRight'} size={14} />
                </button>
                {isOpen && (
                  <div className="orc-meta">
                    <span style={{ color: 'var(--ink-faint)' }}>{t.mTool}</span><span className="or-mono-xs">{r.tool}</span>
                    <span style={{ color: 'var(--ink-faint)' }}>{t.mVersion}</span><span className="or-mono-xs">{r.version}</span>
                    <span style={{ color: 'var(--ink-faint)' }}>{t.mRule}</span><span className="or-mono-xs">{r.rule}</span>
                    <span style={{ color: 'var(--ink-faint)' }}>{t.mQueries}</span><span className="or-mono-xs">{r.queries}</span>
                    <span style={{ color: 'var(--ink-faint)' }}>{t.mReport}</span><span className="or-mono-xs">evals/fixtures/{r.report}</span>
                  </div>
                )}
              </div>
            )
          })}
        </section>
      </Main>
    </>
  )
}
