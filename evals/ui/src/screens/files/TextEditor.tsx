import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { usePrefs } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import type { Messages } from '@/i18n/es'
import { type EvalsFile, type LintProblem, lintFile } from '@/lib/api'
import { saveChecked } from './api'

type Saving = { kind: 'idle' } | { kind: 'saving' } | { kind: 'saved' } | { kind: 'refused' } | { kind: 'conflict' } | { kind: 'error'; message: string }

const int = (lang: string, n: number) => new Intl.NumberFormat(lang).format(n)

// TextEditor edits a simulated person's file as text: eval lint checks it as the person types (debounced),
// its problems are marked on their lines, and a save goes through eval lint again on the server.
export function TextEditor({ file, t, onSaved }: { file: EvalsFile; t: Messages['files']; onSaved: (f: EvalsFile) => void }) {
  const { lang } = usePrefs()
  const qc = useQueryClient()
  const [text, setText] = useState(file.content ?? '')
  const [base, setBase] = useState(file.hash)
  const [saved, setSaved] = useState(file.content ?? '')
  const [problems, setProblems] = useState<LintProblem[]>([])
  const [linting, setLinting] = useState(false)
  const [lintError, setLintError] = useState('')
  const [saving, setSaving] = useState<Saving>({ kind: 'idle' })
  const area = useRef<HTMLTextAreaElement>(null)
  const gutter = useRef<HTMLPreElement>(null)
  const seq = useRef(0)

  // Lint 400 ms after the last keystroke; a slower answer to an older text is dropped.
  useEffect(() => {
    const n = ++seq.current
    setLinting(true)
    const id = setTimeout(() => {
      lintFile(file.path, text)
        .then((ps) => {
          if (n !== seq.current) return
          setProblems(ps)
          setLintError('')
        })
        .catch((e: Error) => n === seq.current && setLintError(e.message))
        .finally(() => n === seq.current && setLinting(false))
    }, 400)
    return () => clearTimeout(id)
  }, [file.path, text])

  const lines = text.split('\n')
  const bad = new Map<number, string[]>()
  for (const p of problems) bad.set(p.line, [...(bad.get(p.line) ?? []), p.message])
  const dirty = text !== saved

  const goTo = (line: number) => {
    const el = area.current
    if (!el) return
    const start = lines.slice(0, Math.max(0, line - 1)).reduce((s, l) => s + l.length + 1, 0)
    el.focus()
    el.setSelectionRange(start, start + (lines[line - 1]?.length ?? 0))
    const lh = parseFloat(getComputedStyle(el).lineHeight) || 19
    el.scrollTop = Math.max(0, (line - 3) * lh)
  }

  const save = async () => {
    setSaving({ kind: 'saving' })
    const r = await saveChecked(file.path, text, base)
    if (r.kind === 'saved') {
      setBase(r.file.hash)
      setSaved(text)
      setSaving({ kind: 'saved' })
      onSaved({ ...r.file, content: text })
    } else if (r.kind === 'refused') {
      setProblems(r.problems)
      setSaving({ kind: 'refused' })
    } else if (r.kind === 'conflict') setSaving({ kind: 'conflict' })
    else setSaving({ kind: 'error', message: r.message })
  }

  const reload = async () => {
    await qc.invalidateQueries({ queryKey: ['file', file.path] })
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
      <div className="orc-editor">
        <pre ref={gutter} className="orc-gutter" aria-label={t.gutterLabel}>
          {lines.map((_, i) => (
            <span key={i} className={bad.has(i + 1) ? 'is-bad' : undefined} title={bad.get(i + 1)?.join('\n')}>{i + 1}</span>
          ))}
        </pre>
        <textarea
          ref={area}
          className="orc-text"
          value={text}
          onChange={(e) => {
            setText(e.target.value)
            if (saving.kind !== 'saving') setSaving({ kind: 'idle' })
          }}
          onScroll={(e) => {
            if (gutter.current) gutter.current.scrollTop = e.currentTarget.scrollTop
          }}
          spellCheck={false}
          wrap="off"
          aria-label={t.editorLabel(file.path)}
          aria-invalid={problems.length > 0}
          aria-describedby="orc-lint"
        />
      </div>

      <div id="orc-lint" aria-live="polite" style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
        {lintError ? (
          <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.lintFailed}{lintError}</span>
        ) : problems.length > 0 ? (
          <>
            <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.problems(int(lang, problems.length))}</span>
            {problems.map((p, i) => (
              <button key={i} type="button" className="orc-problem" data-cur="act" onClick={() => goTo(p.line)} aria-label={`${t.goLine(int(lang, p.line))}: ${p.message}`}>
                <span className="or-mono-xs" style={{ color: 'var(--status-failed)', whiteSpace: 'nowrap' }}>{t.line(int(lang, p.line))}</span>
                <span className="or-mono-xs" style={{ color: 'var(--ink-2)' }}>{p.message}</span>
              </button>
            ))}
          </>
        ) : (
          <span className="or-mono-xs" style={{ color: linting ? 'var(--ink-faint)' : 'var(--status-passed)' }}>{linting ? t.linting : t.lintOk}</span>
        )}
      </div>

      <div style={{ display: 'flex', gap: 'var(--space-2)', alignItems: 'center', flexWrap: 'wrap' }}>
        <or.Button variant="primary" icon="check" onClick={save} disabled={!dirty || saving.kind === 'saving'}>{saving.kind === 'saving' ? t.saving : t.save}</or.Button>
        {dirty && (
          <button type="button" className="orc-btn2" data-cur="act" onClick={() => { setText(saved); setSaving({ kind: 'idle' }) }}>{t.revert}</button>
        )}
        <span role="status" className="or-mono-xs" style={{ color: saving.kind === 'saved' ? 'var(--status-passed)' : saving.kind === 'idle' || saving.kind === 'saving' ? 'var(--ink-muted)' : 'var(--status-failed)' }}>
          {saving.kind === 'saved' ? t.saved : saving.kind === 'refused' ? t.refused : saving.kind === 'conflict' ? t.conflict : saving.kind === 'error' ? t.saveFailed + saving.message : dirty ? t.unsaved : ''}
        </span>
        {saving.kind === 'conflict' && (
          <button type="button" className="orc-btn2" data-cur="act" onClick={reload}>{t.reload}</button>
        )}
      </div>
    </div>
  )
}
