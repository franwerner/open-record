import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { type Agreement, fetchAgreement, fetchJudgeQueue, type JudgeItem, type Mark, reviewJudge } from '@/lib/api'
import { Header, Main } from '@/shell/Shell'
import { num, pct, typing, when } from './trial/types'
import './judge.css'

// Judge: reviewing the judge's answers, question by question (evals/ui/design/Judge.dc.html), from
// GET /api/judge/queue (every answer not yet reviewed), GET /api/judge/agreement (every question, with the person's
// marks) and POST /api/judge/review. A reviewed answer leaves the queue, so its verdict is no longer known here:
// the yes / no / unknown counts are of the answers still to review.

const words = {
  es: {
    title: 'Juez', summary: 'Resumen del juez', filters: 'Filtros',
    eyebrow: (q: string, c: string) => `${q} PREGUNTAS · ${c} CASOS`, h1a: (n: string) => `${n} respuestas del juez.`, h1b: (n: string) => `Revisaste ${n}.`,
    lede: (u: string, d: string) => `Si el juez se equivoca, los casos mienten. Empezá por las ${u} que no supo responder y por las ${d} preguntas donde dijo sí y no en el mismo caso.`,
    barTitle: 'lo que respondió · sin revisar', yes: 'sí', no: 'no', unk: 'no sé', reviewedTitle: 'lo que revisaste',
    sFirst: 'Revisar primero', sFirstNote: 'no sé + divididas', sUnk: 'No sé', sUnkNote: 'nunca cuenta como pasado', sDiv: 'Divididas', sDivNote: 'sí y no en la misma pregunta', sMine: 'Tu acuerdo', sMineNote: 'de acuerdo sobre lo que marcaste',
    listLabel: 'Preguntas', titles: { first: 'Para revisar primero', unk: 'Las que no supo', div: 'Las divididas', mine: 'Las que ya marcaste', all: 'Todas las preguntas' }, listMeta: 'clic para ver sus respuestas',
    counts: (y: string, n: string, u: number, us: string) => `${y} sí · ${n} no${u ? ` · ${us} no sé` : ''}`, notMarked: 'sin marcar', agreePct: (p: string, m: string) => `${p} de acuerdo · ${m} marcadas`,
    detailLabel: 'Detalle', showing: 'primero las que no supo y las que dijo no', markLabel: 'Tu marca', agree: 'De acuerdo', disagree: 'En desacuerdo', unsure: 'No sé', openCase: 'Abrir el caso',
    vYes: 'juez: sí', vNo: 'juez: no', vUnk: 'juez: no sé', trial: (i: number) => `intento ${i}`, answers: 'Respuestas',
    material: 'Lo que leyó el juez', openTrial: 'Abrir el intento', noMaterial: 'No se guardó lo que leyó: abrí el intento',
    fromCase: 'pregunta del caso como está hoy', fromLabel: 'pregunta tomada de la etiqueta del chequeo',
    keys: { mark: 'marcar', open: 'abrir el intento', move: 'moverse' },
    allReviewed: 'Ya revisaste todas las respuestas de esta pregunta.', none: 'No hay respuestas del juez todavía.', noMatch: 'Ninguna pregunta en este filtro.',
    loading: 'Cargando…', loadFailed: 'No se pudo leer el juez: ', markFailed: 'No se pudo guardar la marca: ',
  },
  en: {
    title: 'Judge', summary: 'Judge summary', filters: 'Filters',
    eyebrow: (q: string, c: string) => `${q} QUESTIONS · ${c} CASES`, h1a: (n: string) => `${n} judge answers.`, h1b: (n: string) => `You reviewed ${n}.`,
    lede: (u: string, d: string) => `If the judge is wrong, the cases lie. Start with the ${u} it could not answer and the ${d} questions where it said yes and no in the same case.`,
    barTitle: 'what it answered · not reviewed', yes: 'yes', no: 'no', unk: 'unknown', reviewedTitle: 'what you reviewed',
    sFirst: 'Review first', sFirstNote: 'unknown + divided', sUnk: 'Unknown', sUnkNote: 'never counts as passed', sDiv: 'Divided', sDivNote: 'yes and no on one question', sMine: 'Your agreement', sMineNote: 'agree over what you marked',
    listLabel: 'Questions', titles: { first: 'Review these first', unk: 'The ones it could not answer', div: 'The divided ones', mine: 'The ones you marked', all: 'Every question' }, listMeta: 'click to see its answers',
    counts: (y: string, n: string, u: number, us: string) => `${y} yes · ${n} no${u ? ` · ${us} unknown` : ''}`, notMarked: 'not marked', agreePct: (p: string, m: string) => `${p} agree · ${m} marked`,
    detailLabel: 'Detail', showing: 'unknown and no answers first', markLabel: 'Your mark', agree: 'Agree', disagree: 'Disagree', unsure: 'Can’t tell', openCase: 'Open the case',
    vYes: 'judge: yes', vNo: 'judge: no', vUnk: 'judge: unknown', trial: (i: number) => `trial ${i}`, answers: 'Answers',
    material: 'What the judge read', openTrial: 'Open the trial', noMaterial: 'What it read was not kept: open the trial',
    fromCase: 'question from the case as it is now', fromLabel: 'question taken from the check’s label',
    keys: { mark: 'mark', open: 'open the trial', move: 'move' },
    allReviewed: 'You reviewed every answer of this question.', none: 'The judge has no answers yet.', noMatch: 'No question in this filter.',
    loading: 'Loading…', loadFailed: 'The judge could not be read: ', markFailed: 'The mark could not be saved: ',
  },
}

type Filter = 'first' | 'unk' | 'div' | 'mine'
const qid = (benchmark: string, key: string) => `${benchmark}|${key}`
const aid = (i: JudgeItem) => `${i.run}:${i.trial}:${i.key}:${i.call}`
const vrank = { unknown: 0, no: 1, yes: 2 }
const MARKS: Mark[] = ['agree', 'disagree', 'unsure']

type Row = { a: Agreement; id: string; items: JudgeItem[]; y: number; n: number; u: number; marked: number }

export function Judge() {
  const t = useT(words)
  const { lang } = usePrefs()
  const navigate = useNavigate()
  const qc = useQueryClient()
  // Every answer still to review: the counts and the divided questions need all of them, not a page.
  const queue = useQuery({ queryKey: ['judge', 'queue'], queryFn: () => fetchJudgeQueue('', 100000) })
  const agreement = useQuery({ queryKey: ['judge', 'agreement'], queryFn: fetchAgreement })
  const [filter, setFilter] = useState<Filter>('first')
  const [selId, setSel] = useState<string | null>(null)
  const [cur, setCur] = useState(0)
  // Answers marked here, kept in view with their mark after they leave the queue.
  const [marked, setMarked] = useState<Record<string, { item: JudgeItem; mark: Mark }>>({})
  const review = useMutation({
    mutationFn: ({ item, mark }: { item: JudgeItem; mark: Mark }) => reviewJudge(item, mark, ''),
    onSuccess: (_, { item, mark }) => {
      setMarked((m) => ({ ...m, [aid(item)]: { item, mark } }))
      qc.invalidateQueries({ queryKey: ['judge'] })
    },
  })

  const items = queue.data?.items ?? []
  const questions = agreement.data ?? []
  const byQ = new Map<string, JudgeItem[]>()
  for (const it of items) byQ.set(qid(it.benchmark, it.key), [...(byQ.get(qid(it.benchmark, it.key)) ?? []), it])
  const rows: Row[] = questions.map((a) => {
    const its = byQ.get(qid(a.benchmark, a.key)) ?? []
    const c = (v: string) => its.filter((i) => i.verdict === v).length
    return { a, id: qid(a.benchmark, a.key), items: its, y: c('yes'), n: c('no'), u: c('unknown'), marked: a.agree + a.disagree + a.unsure }
  })
  const divided = (r: Row) => r.y > 0 && r.n > 0
  const sum = (f: (r: Row) => number) => rows.reduce((s, r) => s + f(r), 0)
  const total = sum((r) => r.a.answers)
  const reviewed = sum((r) => r.marked)
  const yes = sum((r) => r.y), no = sum((r) => r.n), unk = sum((r) => r.u)
  const nDiv = rows.filter(divided).length
  const nFirst = rows.filter((r) => r.u > 0 || divided(r)).length
  const agreeAll = sum((r) => r.a.agree), disagreeAll = sum((r) => r.a.disagree)
  const cases = new Set(questions.map((a) => a.benchmark)).size

  const match = (r: Row) => (filter === 'unk' ? r.u > 0 : filter === 'div' ? divided(r) : filter === 'mine' ? r.marked > 0 : r.u > 0 || divided(r))
  let visible = rows.filter(match)
  // With nothing unknown or divided left, "review first" is every question that still has answers to review.
  const fellBack = filter === 'first' && !visible.length
  if (fellBack) visible = rows.filter((r) => r.items.length > 0)
  if (filter === 'first') visible = [...visible].sort((a, b) => Number(b.u > 0) - Number(a.u > 0) || Number(divided(b)) - Number(divided(a)))
  // A question picked here stays open after its last answer to review is marked and it leaves the filter.
  const sel = visible.find((r) => r.id === selId) ?? rows.find((r) => r.id === selId) ?? visible[0]

  // The selected question's answers: the ones to review, unknown and no first, and the ones marked here.
  const kept = Object.values(marked).filter((m) => sel && qid(m.item.benchmark, m.item.key) === sel.id && !sel.items.some((i) => aid(i) === aid(m.item)))
  const answers = sel ? [...sel.items, ...kept.map((m) => m.item)].sort((a, b) => vrank[a.verdict] - vrank[b.verdict] || a.date.localeCompare(b.date) || a.trial - b.trial) : []
  const curI = Math.min(cur, Math.max(0, answers.length - 1))
  const markOf = (i: JudgeItem) => marked[aid(i)]?.mark

  const doMark = (i: number, mark: Mark) => {
    const item = answers[i]
    if (!item || review.isPending) return
    review.mutate({ item, mark })
    const next = answers.findIndex((a, j) => j > i && !markOf(a))
    setCur(next >= 0 ? next : i)
  }
  const choose = (id: string) => {
    setSel(id)
    setCur(0)
  }

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (typing(e) || e.altKey || e.ctrlKey || e.metaKey || !answers.length) return
      const el = e.target as HTMLElement
      const k = MARKS[['1', '2', '3'].indexOf(e.key)]
      if (k) doMark(curI, k)
      else if (e.key === 'j' || e.key === 'ArrowDown') setCur(Math.min(answers.length - 1, curI + 1))
      else if (e.key === 'k' || e.key === 'ArrowUp') setCur(Math.max(0, curI - 1))
      else if (e.key === 'Enter' && !el.closest('button, a, summary')) navigate(`/runs/${answers[curI].run}/trials/${answers[curI].trial}`)
      else return
      e.preventDefault()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  if (queue.isPending || agreement.isPending)
    return (<div className="scr-judge"><Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header><Main><p className="body or-muted">{t.loading}</p></Main></div>)
  const err = queue.error ?? agreement.error
  if (err)
    return (<div className="scr-judge"><Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.loadFailed}{err.message}</p></Main></div>)

  const w = (n: number, of: number) => `${of ? ((n / of) * 100).toFixed(1) : 0}%`
  const pick = (f: Filter) => () => setFilter(filter === f ? 'first' : f)
  const stats = [
    { i: 2, status: null, label: t.sFirst, value: num(nFirst, lang), note: t.sFirstNote, f: 'first' as Filter },
    { i: 3, status: 'unknown', label: t.sUnk, value: num(unk, lang), note: t.sUnkNote, f: 'unk' as Filter },
    { i: 4, status: 'unstable', label: t.sDiv, value: num(nDiv, lang), note: t.sDivNote, f: 'div' as Filter },
    { i: 5, status: null, label: t.sMine, value: agreeAll + disagreeAll ? pct(agreeAll / (agreeAll + disagreeAll), lang) : '—', note: t.sMineNote, f: 'mine' as Filter },
  ]
  const [role, name] = sel ? sel.a.benchmark.split('/') : ['', '']
  const aspect = sel?.items[0]?.label.split(' ')[0] ?? answers[0]?.label.split(' ')[0]

  return (
    <div className="scr-judge">
      <Header><span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t.title}</span></Header>
      <Main>
        <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', display: 'grid', gridTemplateColumns: 'minmax(0, 1.2fr) minmax(0, 1fr)', gap: 'var(--space-8)', alignItems: 'center', padding: 'var(--space-10) var(--space-10) var(--space-10) var(--space-12)' }}>
          <or.ParticleField density={0.6} />
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', minWidth: 0 }}>
            <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{t.eyebrow(num(questions.length, lang), num(cases, lang))}</span>
            <h1 style={{ margin: 0, fontSize: 56, lineHeight: '62px', fontWeight: 300, letterSpacing: '-0.025em', color: 'var(--ink)' }}>
              <span style={{ display: 'block' }}>{t.h1a(num(total, lang))}</span>
              <span style={{ display: 'block', color: 'var(--ink-muted)' }}>{t.h1b(num(reviewed, lang))}</span>
            </h1>
            <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)', maxWidth: 520 }}>{t.lede(num(unk, lang), num(nDiv, lang))}</p>
          </div>
          <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', minWidth: 0 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}><span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.barTitle}</span><span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{num(yes + no + unk, lang)}</span></div>
            <div className="orc-stack" style={{ height: 14 }}>
              <span style={{ width: w(yes, total), background: 'var(--status-passed)' }} /><span style={{ width: w(no, total), background: 'var(--status-failed)' }} /><span style={{ width: w(unk, total), background: 'var(--status-unknown)' }} />
            </div>
            <div className="or-mono-xs" style={{ display: 'flex', gap: 'var(--space-5)', color: 'var(--ink-muted)' }}>
              <span><span aria-hidden="true" style={{ color: 'var(--status-passed)' }}>■</span> {t.yes} {num(yes, lang)}</span>
              <span><span aria-hidden="true" style={{ color: 'var(--status-failed)' }}>■</span> {t.no} {num(no, lang)}</span>
              <span><span aria-hidden="true" style={{ color: 'var(--status-unknown)' }}>■</span> {t.unk} {num(unk, lang)}</span>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', paddingTop: 'var(--space-4)' }}><span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.reviewedTitle}</span><span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{num(reviewed, lang)} / {num(total, lang)}</span></div>
            <div className="orc-stack" style={{ height: 14 }}><span style={{ width: total ? `${Math.max(0.5, (reviewed / total) * 100).toFixed(1)}%` : '0%', background: 'var(--ink)' }} /></div>
          </div>
        </section>

        <section aria-label={t.filters} style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 'var(--space-4)' }}>
          {stats.map((s) => (
            <div key={s.f} className="or-enter" data-cur="act" style={{ ['--i' as string]: s.i, display: 'grid' }}>
              <or.StatCard status={s.status} label={s.label} value={s.value} note={s.note} asButton selected={filter === s.f} onClick={pick(s.f)} />
            </div>
          ))}
        </section>

        <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1.15fr) minmax(0, 1fr)', gap: 'var(--space-8)', alignItems: 'start' }}>
          <section aria-label={t.listLabel} style={{ display: 'flex', flexDirection: 'column', minWidth: 0 }}>
            <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', gap: 'var(--space-3)', paddingBottom: 'var(--space-3)' }}>
              <h2 className="orc-h2">{fellBack ? t.titles.all : t.titles[filter]}</h2>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.listMeta}</span>
            </div>
            {!visible.length && <p className="body or-muted">{questions.length ? t.noMatch : t.none}</p>}
            {visible.map((r, i) => {
              const of = r.a.answers
              const agreeRate = r.a.rate
              return (
                <button key={r.id} type="button" className={`orc-q or-enter${sel?.id === r.id ? ' is-on' : ''}`} data-cur="act" aria-pressed={sel?.id === r.id} onClick={() => choose(r.id)} style={{ ['--i' as string]: 6 + Math.min(i, 20) }}>
                  <span style={{ display: 'flex', flexDirection: 'column', gap: 4, minWidth: 0 }}>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{r.a.benchmark} · <span style={{ color: 'var(--ink)' }}>{r.a.key}</span></span>
                    <span style={{ fontSize: 14, lineHeight: '20px', color: 'var(--ink-2)', overflow: 'hidden', display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical' }}>{r.a.question}</span>
                  </span>
                  <span style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <span className="orc-stack"><span style={{ width: w(r.y, of), background: 'var(--status-passed)' }} /><span style={{ width: w(r.n, of), background: 'var(--status-failed)' }} /><span style={{ width: w(r.u, of), background: 'var(--status-unknown)' }} /></span>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{t.counts(num(r.y, lang), num(r.n, lang), r.u, num(r.u, lang))}</span>
                    <span className="or-mono-xs" style={{ color: agreeRate == null ? 'var(--ink-faint)' : agreeRate >= 0.8 ? 'var(--status-passed)' : agreeRate >= 0.5 ? 'var(--status-unstable)' : 'var(--status-failed)' }}>
                      {agreeRate == null ? t.notMarked : t.agreePct(pct(agreeRate, lang), num(r.marked, lang))}
                    </span>
                  </span>
                </button>
              )
            })}
          </section>

          {sel ? (
            <section aria-label={t.detailLabel} style={{ position: 'sticky', top: 24, display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', minWidth: 0, padding: 'var(--space-6)', border: '1px solid var(--line)', borderRadius: 'var(--radius-xl)', background: 'var(--surface)' }}>
              <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{sel.a.benchmark} · {sel.a.key}{aspect ? ` · ${aspect}` : ''}</span>
              <span style={{ display: 'inline-flex', alignItems: 'flex-start', gap: 8 }}><or.Icon name="gavel" size={16} /><span style={{ fontSize: 17, lineHeight: '25px', fontWeight: 500 }}>{sel.a.question}</span></span>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.counts(num(sel.y, lang), num(sel.n, lang), sel.u, num(sel.u, lang))} · {t.showing}</span>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)', display: 'flex', gap: 'var(--space-4)', flexWrap: 'wrap' }}>
                <span><kbd className="or-kbd">1</kbd> <kbd className="or-kbd">2</kbd> <kbd className="or-kbd">3</kbd> {t.keys.mark}</span>
                <span><kbd className="or-kbd">j</kbd> <kbd className="or-kbd">k</kbd> {t.keys.move}</span>
                <span><kbd className="or-kbd">↵</kbd> {t.keys.open}</span>
              </span>
              {review.error ? <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.markFailed}{review.error.message}</span> : null}
              {!answers.length && <p className="body or-muted" style={{ margin: 0 }}>{t.allReviewed}</p>}
              <div role="list" aria-label={t.answers} style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
                {answers.map((a, ai) => {
                  const m = markOf(a)
                  const status = a.verdict === 'yes' ? 'passed' : a.verdict === 'no' ? 'failed' : 'unknown'
                  const label = a.verdict === 'yes' ? t.vYes : a.verdict === 'no' ? t.vNo : t.vUnk
                  const trialLink = `/runs/${a.run}/trials/${a.trial}`
                  return (
                    <div key={aid(a)} role="listitem" className={`orc-ans or-enter${ai === curI ? ' is-cur' : ''}`} style={{ ['--i' as string]: 3 + Math.min(ai, 12) }} onFocus={() => setCur(ai)} onPointerDown={() => setCur(ai)}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 'var(--space-2)' }}>
                        <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{when(a.date, lang)} · {t.trial(a.trial + 1)}</span>
                        <or.StatusBadge status={status} label={label} />
                      </div>
                      <span style={{ fontSize: 13, lineHeight: '20px', color: 'var(--ink-2)', overflowWrap: 'anywhere' }}>{a.why || '—'}</span>
                      {a.question_from !== 'run' ? <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{a.question_from === 'case' ? t.fromCase : t.fromLabel}</span> : null}
                      {a.material_kept && a.material ? (
                        <details className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>
                          <summary data-cur="act">{t.material}</summary>
                          <pre className="orc-mat">{a.material}</pre>
                        </details>
                      ) : (
                        <Link to={trialLink} data-cur="open" className="or-mono-xs orc-lnk">{t.noMaterial} →</Link>
                      )}
                      <div className="orc-mk" role="group" aria-label={t.markLabel}>
                        {MARKS.map((k) => (
                          <button key={k} type="button" data-cur="act" aria-pressed={m === k} disabled={review.isPending} onClick={() => doMark(ai, k)}>{t[k]}</button>
                        ))}
                      </div>
                    </div>
                  )
                })}
              </div>
              {role && name ? <Link to={`/cases/${role}/${name}`} data-cur="act" className="or-mono-xs orc-lnk">{t.openCase} →</Link> : null}
            </section>
          ) : null}
        </div>
      </Main>
    </div>
  )
}
