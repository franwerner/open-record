import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { fetchAgreement, type JudgeItem, type Mark, reviewJudge } from '@/lib/api'
import { words } from './words'

const verdictStatus: Record<string, string> = { yes: 'passed', no: 'failed', unknown: 'unknown' }

// The judge panel: agreement per question of this case, then its judge answers not yet reviewed, one at a time.
export function JudgePanel({ benchmark, queue }: { benchmark: string; queue: { items: JudgeItem[]; counts: Record<string, number> } | undefined }) {
  const t = useT(words)
  const { lang } = usePrefs()
  const qc = useQueryClient()
  const agreement = useQuery({ queryKey: ['agreement'], queryFn: fetchAgreement })
  const [idx, setIdx] = useState(0)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const items = queue?.items ?? []
  const item = items[idx]
  const pct = new Intl.NumberFormat(lang, { style: 'percent', maximumFractionDigits: 0 })
  const time = new Intl.DateTimeFormat(lang, { hour: '2-digit', minute: '2-digit' })
  const mark = (m: Mark) => async () => {
    if (!item) return
    setBusy(true)
    try {
      await reviewJudge(item, m)
      setError('')
      setIdx(idx + 1)
      qc.invalidateQueries({ queryKey: ['agreement'] })
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }
  const reload = () => {
    setIdx(0)
    qc.invalidateQueries({ queryKey: ['judge-queue', benchmark] })
  }
  const questions = (agreement.data ?? []).filter((a) => a.benchmark === benchmark)

  return (
    <>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
        <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.jPerQ}</span>
        {questions.map((a) => {
          const marked = a.agree + a.disagree
          const c = a.rate == null ? 'var(--line-strong)' : a.rate >= 0.8 ? 'var(--status-passed)' : a.rate >= 0.5 ? 'var(--status-unstable)' : 'var(--status-failed)'
          return (
            <div key={a.key} style={{ display: 'grid', gridTemplateColumns: '64px minmax(0, 1fr) auto', gap: 'var(--space-3)', alignItems: 'center' }} title={a.question}>
              <span className="or-mono-sm">{a.key}</span>
              <span className="or-passbar-track" style={{ width: '100%' }}>
                <span className="or-passbar-fill orc-agree" style={{ width: `${(a.rate ?? 0) * 100}%`, background: c }} />
              </span>
              <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{a.rate == null ? t.jAnswers(a.answers) : t.jRate(pct.format(a.rate), marked, a.answers)}</span>
            </div>
          )
        })}
      </div>
      {item && (
        <>
          <div className="or-enter" key={idx} style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', padding: 'var(--space-4)', border: '1px solid var(--line)', borderRadius: 'var(--radius-lg)', background: 'var(--surface)' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 'var(--space-2)' }}>
              <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.jWhere(time.format(new Date(item.date)), item.trial + 1, item.step)} · {item.key}</span>
              <or.StatusBadge status={verdictStatus[item.verdict]} label={t.jVerdict[item.verdict]} />
            </div>
            <span style={{ fontSize: 15, lineHeight: '22px', fontWeight: 500 }}>{item.question}</span>
            <span className="body-sm" style={{ color: 'var(--ink-muted)' }}>
              <b style={{ color: 'var(--ink)', fontWeight: 600 }}>{t.jReason} </b>
              {item.why}
            </span>
            <Link to={`/runs/${item.run}/trials/${item.trial}`} className="or-mono-xs" data-cur="open" style={{ color: 'var(--ink-muted)' }}>
              {item.material_kept ? t.jOpen : t.jMaterialNotKept}
            </Link>
          </div>
          <div style={{ display: 'flex', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
            <or.Button onClick={mark('agree')} disabled={busy}>{t.jAgree}</or.Button>
            <or.Button onClick={mark('disagree')} disabled={busy}>{t.jDisagree}</or.Button>
            <or.Button onClick={mark('unsure')} disabled={busy}>{t.jUnsure}</or.Button>
          </div>
          {error && <span className="body-sm" style={{ color: 'var(--status-failed)' }}>{t.jFailed}{error}</span>}
        </>
      )}
      {!item && queue && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)', padding: 'var(--space-4)', borderRadius: 'var(--radius-lg)', background: 'var(--surface-hover)' }}>
          <span style={{ fontSize: 15, fontWeight: 500 }}>{items.length ? t.jDone : t.jNone}</span>
          {items.length > 0 && <span className="body-sm" style={{ color: 'var(--ink-muted)' }}>{t.jDoneText}</span>}
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 'var(--space-2)', paddingTop: 'var(--space-4)', marginTop: 'auto', borderTop: '1px solid var(--line)' }}>
        <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{item ? t.jProgress(idx + 1, items.length) : items.length ? t.jProgressDone(items.length) : ''}</span>
        <or.Button variant="ghost" onClick={reload}>{t.jReset}</or.Button>
      </div>
    </>
  )
}
