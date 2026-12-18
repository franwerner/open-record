import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useSearchParams } from 'react-router'
import { usePrefs, useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { type Changed, copyCase, type EvalsFile, fetchCases, fetchChanged, fetchDiff, fetchFile, fetchFiles, type Status } from '@/lib/api'
import type { Messages } from '@/i18n/es'
import { CaseForm } from '@/screens/case/CaseForm'
import { Header, Main } from '@/shell/Shell'
import { diffLines } from './files/api'
import { TextEditor } from './files/TextEditor'
import './files.css'

// Files: the case files and simulated people's files the UI edits, and what changed in evals/ since the last
// commit (evals/ui/design/Files.dc.html). A case file is edited through the case's form, which goes in the slot
// of the chosen file's panel; a person's file is edited as text, checked by eval lint as it is typed.
// The UI never commits.

const ROLES = ['conversational', 'worker', 'guard', 'orchestrator']
const caseStatus: Record<Status, string> = { failing: 'failing', unstable: 'unstable', passing: 'passing', never: 'never-ran' }
const MAX_DIFF = 80

const isCase = (p: string) => p.startsWith('cases/')
const dirOf = (p: string) => p.slice(0, p.lastIndexOf('/'))
const baseOf = (p: string) => p.slice(p.lastIndexOf('/') + 1)
const nameOf = (p: string) => (isCase(p) ? baseOf(p).replace(/\.yaml$/, '') : baseOf(p))
const caseKey = (p: string) => p.replace(/^cases\//, '').replace(/\.yaml$/, '')
const groupRank = (g: string) => {
  const role = g.startsWith('cases/') ? ROLES.indexOf(g.slice(6)) : -1
  return g.startsWith('cases/') ? (role < 0 ? ROLES.length : role) : 100
}
const int = (lang: string, n: number) => new Intl.NumberFormat(lang).format(n)

export function Files() {
  const t = useT('files')
  const { lang } = usePrefs()
  const qc = useQueryClient()
  const files = useQuery({ queryKey: ['files'], queryFn: fetchFiles })
  const cases = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const changed = useQuery({ queryKey: ['git-status'], queryFn: fetchChanged })
  const [params, setParams] = useSearchParams()
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const [copying, setCopying] = useState(false)
  const [copyError, setCopyError] = useState('')

  const all = files.data ?? []
  const status = new Map((cases.data ?? []).map((c) => [`${c.role}/${c.name}`, c.status]))
  const git = new Map((changed.data ?? []).map((c) => [c.path, c.status]))
  const firstBad = all.find((f) => isCase(f.path) && status.get(caseKey(f.path)) === 'failing')
  const selPath = params.get('path') ?? firstBad?.path ?? all[0]?.path ?? ''
  const select = (p: string) => setParams({ path: p }, { replace: true })
  const selFile = useQuery({ queryKey: ['file', selPath], queryFn: () => fetchFile(selPath), enabled: !!selPath })

  if (files.isPending) return (<><Header><Title t={t.title} /></Header><Main><p className="body or-muted">{t.loading}</p></Main></>)
  if (files.error) return (<><Header><Title t={t.title} /></Header><Main><p className="body" style={{ color: 'var(--status-failed)' }}>{t.failed}{files.error.message}</p></Main></>)

  const tagOf = (p: string) => {
    const s = git.get(`evals/${p}`)
    if (!s) return null
    return s === '??' || s.includes('A') ? { text: t.newTag, color: 'var(--status-passed)' } : s.includes('D') ? { text: t.delTag, color: 'var(--status-failed)' } : { text: t.modTag, color: 'var(--status-unstable)' }
  }
  const q = query.toLowerCase()
  const groupNames = [...new Set(all.map((f) => dirOf(f.path)))].sort((a, b) => groupRank(a) - groupRank(b) || a.localeCompare(b))
  const selGroup = dirOf(selPath)
  const groups = groupNames.flatMap((g) => {
    const list = all.filter((f) => dirOf(f.path) === g).sort((a, b) => a.path.localeCompare(b.path))
    const shown = list.filter((f) => !q || nameOf(f.path).toLowerCase().includes(q))
    if (q && !shown.length) return []
    const isOpen = q ? true : (open[g] ?? g === selGroup)
    return [{ name: g, count: list.length, files: shown, isOpen }]
  })

  const sel = all.find((f) => f.path === selPath)
  const selIsCase = isCase(selPath)
  const selStatus = selIsCase ? caseStatus[status.get(caseKey(selPath)) ?? 'never'] : 'skipped'
  const nChanged = changed.data?.length ?? 0

  const duplicate = async () => {
    if (!selIsCase) return
    const base = nameOf(selPath).replace(/-copy\d*$/, '')
    const taken = new Set(all.map((f) => f.path))
    let n = 1
    let path = ''
    do {
      path = `${selGroup}/${base}-copy${n > 1 ? n : ''}.yaml`
      n++
    } while (taken.has(path))
    setCopying(true)
    setCopyError('')
    try {
      const f = await copyCase(selPath, path)
      await Promise.all([qc.invalidateQueries({ queryKey: ['files'] }), qc.invalidateQueries({ queryKey: ['git-status'] }), qc.invalidateQueries({ queryKey: ['cases'] })])
      select(f.path)
    } catch (e) {
      setCopyError((e as Error).message)
    } finally {
      setCopying(false)
    }
  }

  const onSaved = (f: EvalsFile) => {
    qc.setQueryData(['file', f.path], f)
    void qc.invalidateQueries({ queryKey: ['git-status'] })
    void qc.invalidateQueries({ queryKey: ['git-diff'] })
  }
  // A case saved through its form: the tree, the case's status and what changed since the last commit.
  const onFormSaved = () => {
    void qc.invalidateQueries({ queryKey: ['git-status'] })
    void qc.invalidateQueries({ queryKey: ['git-diff'] })
    void qc.invalidateQueries({ queryKey: ['files'] })
    void qc.invalidateQueries({ queryKey: ['cases'] })
  }

  return (
    <>
      <Header><Title t={t.title} /></Header>
      <Main>
        <div className="orc-files" style={{ display: 'contents' }}>
          <section aria-label={t.summary} data-theme="dark" className="or-enter" style={{ position: 'relative', overflow: 'hidden', borderRadius: 'var(--radius-2xl)', background: 'var(--surface-ink)', color: 'var(--on-surface-ink)', padding: 'var(--space-10) var(--space-10) var(--space-10) var(--space-12)' }}>
            <or.ParticleField density={0.6} />
            <div style={{ position: 'relative', display: 'flex', flexDirection: 'column', gap: 'var(--space-4)', maxWidth: 760 }}>
              <span className="eyebrow" style={{ color: 'var(--ink-muted)' }}>{t.eyebrow}</span>
              <h1 style={{ margin: 0, fontSize: 56, lineHeight: '62px', fontWeight: 300, letterSpacing: '-0.025em', color: 'var(--ink)' }}>
                <span style={{ display: 'block' }}>{t.h1a(int(lang, all.length))}</span>
                {changed.data && <span style={{ display: 'block', color: 'var(--ink-muted)' }}>{nChanged ? t.h1bDirty(int(lang, nChanged)) : t.h1bClean}</span>}
              </h1>
              <p className="body-lg" style={{ margin: 0, color: 'var(--ink-2)' }}>{t.lede}</p>
            </div>
          </section>

          <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 0.9fr) minmax(0, 1.1fr)', gap: 'var(--space-8)', alignItems: 'start' }}>
            <section aria-label={t.treeLabel} className="or-enter" style={{ ['--i' as string]: 2, display: 'flex', flexDirection: 'column', gap: 'var(--space-3)', minWidth: 0 }}>
              <input className="or-input orc-search" type="search" value={query} onChange={(e) => setQuery(e.target.value)} placeholder={t.searchPh} aria-label={t.searchPh} />
              <div style={{ display: 'flex', flexDirection: 'column', border: '1px solid var(--line)', borderRadius: 'var(--radius-xl)', overflow: 'hidden' }}>
                {groups.length === 0 && <p className="body or-muted" style={{ padding: 12, margin: 0 }}>{t.noMatch}</p>}
                {groups.map((g) => (
                  <div key={g.name} style={{ display: 'contents' }}>
                    <button type="button" className="orc-grp" data-cur="act" aria-expanded={g.isOpen} onClick={() => setOpen({ ...open, [g.name]: !g.isOpen })}>
                      <or.Icon name={g.isOpen ? 'chevronDown' : 'chevronRight'} size={14} />
                      <span className="or-mono-sm" style={{ flex: 1 }}>{g.name}</span>
                      <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{int(lang, g.count)}</span>
                    </button>
                    {g.isOpen && g.files.map((f) => {
                      const tag = tagOf(f.path)
                      const st = isCase(f.path) ? caseStatus[status.get(caseKey(f.path)) ?? 'never'] : 'skipped'
                      return (
                        <button key={f.path} type="button" className={`orc-file${f.path === selPath ? ' is-on' : ''}`} data-cur="act" aria-current={f.path === selPath ? 'true' : undefined} onClick={() => select(f.path)}>
                          <or.StatusDot status={st} />
                          <span className="or-mono-sm" style={{ whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{nameOf(f.path)}</span>
                          <span className="or-mono-xs" style={{ color: tag ? tag.color : 'var(--ink-faint)' }}>{tag ? tag.text : isCase(f.path) ? '' : t.people}</span>
                        </button>
                      )
                    })}
                  </div>
                ))}
              </div>
            </section>

            <div style={{ position: 'sticky', top: 24, display: 'flex', flexDirection: 'column', gap: 'var(--space-6)', minWidth: 0 }}>
              {sel && (
                <section aria-label={t.fileLabel} className="orc-panel or-enter" style={{ ['--i' as string]: 3 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 'var(--space-3)' }}>
                    <span className="or-mono-sm" style={{ fontWeight: 500, overflowWrap: 'anywhere' }}>{sel.path}</span>
                    <span className="or-mono-xs" style={{ color: 'var(--ink-faint)', whiteSpace: 'nowrap' }}>{selIsCase ? t.case : t.person}</span>
                  </div>
                  {selIsCase && (
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 14, color: 'var(--ink-2)' }}>
                      <or.StatusDot status={selStatus} />{t.st[selStatus] ?? ''}
                    </div>
                  )}
                  {selIsCase && (
                    <div style={{ display: 'flex', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
                      <a href="#orc-form-slot" className="orc-btn2" data-cur="open"><or.Icon name="pencil" size={14} />{t.edit}</a>
                      <button type="button" className="orc-btn2" data-cur="act" onClick={duplicate} disabled={copying}><or.Icon name="file" size={14} />{copying ? t.duplicating : t.duplicate}</button>
                    </div>
                  )}
                  {selIsCase && <span className="caption" style={{ color: 'var(--ink-faint)' }}>{t.lintNote}</span>}
                  {copyError && <span className="or-mono-xs" role="alert" style={{ color: 'var(--status-failed)' }}>{t.duplicateFailed}{copyError}</span>}

                  {selFile.isPending && <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.loading}</span>}
                  {selFile.error && <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.failed}{selFile.error.message}</span>}
                  {selFile.data && (selIsCase ? (
                    // The case's form, in the slot of the chosen file's panel.
                    <section id="orc-form-slot" aria-label={t.formSlot} className="orc-slot">
                      <CaseForm key={selFile.data.path} path={selFile.data.path} onSaved={onFormSaved} />
                    </section>
                  ) : (
                    <TextEditor key={`${selFile.data.path}@${selFile.data.hash}`} file={selFile.data} t={t} onSaved={onSaved} />
                  ))}
                </section>
              )}

              <section aria-label={t.changesLabel} className="orc-panel or-enter" style={{ ['--i' as string]: 4 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
                  <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.changes}</span>
                  <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>git status · evals/</span>
                </div>
                {changed.error && <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.failed}{changed.error.message}</span>}
                {changed.data && nChanged === 0 && (
                  <>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-3)' }}><or.Seal label={t.cleanLabel} /></div>
                    <span style={{ fontSize: 14, color: 'var(--ink-2)' }}>{t.cleanText}</span>
                  </>
                )}
                {(changed.data ?? []).map((c) => <ChangedFile key={c.path} c={c} t={t} lang={lang} />)}
                <span className="caption" style={{ color: 'var(--ink-faint)' }}>{t.noCommit}</span>
              </section>
            </div>
          </div>
        </div>
      </Main>
    </>
  )
}

// ChangedFile is one file of evals/ that differs from the last commit, with its diff.
function ChangedFile({ c, t, lang }: { c: Changed; t: Messages['files']; lang: string }) {
  const diff = useQuery({ queryKey: ['git-diff', c.path], queryFn: () => fetchDiff(c.path) })
  const lines = diff.data ? diffLines(diff.data.diff) : []
  const isNew = c.status === '??' || c.status.includes('A')
  const tag = isNew ? t.newTag : c.status.includes('D') ? t.delTag : t.modTag
  const color = isNew ? 'var(--status-passed)' : c.status.includes('D') ? 'var(--status-failed)' : 'var(--status-unstable)'
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)', minWidth: 0 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 'var(--space-3)' }}>
        <span className="or-mono-sm" style={{ overflowWrap: 'anywhere' }}>{c.path}</span>
        <span className="or-mono-xs" style={{ color, whiteSpace: 'nowrap' }}>{tag}</span>
      </div>
      {diff.error && <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.diffFailed}{diff.error.message}</span>}
      {diff.data && lines.length > 0 && <or.InlineDiff file={c.path} lines={lines.slice(0, MAX_DIFF)} />}
      {lines.length > MAX_DIFF && <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.moreLines(int(lang, lines.length - MAX_DIFF))}</span>}
    </div>
  )
}

function Title({ t }: { t: string }) {
  return <span className="or-mono-sm" style={{ color: 'var(--ink)' }}>{t}</span>
}
