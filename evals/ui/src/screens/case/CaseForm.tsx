import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type ReactNode, useEffect, useMemo, useState } from 'react'
import { type Document, isMap, isScalar, isSeq, type Node, type Pair, parseDocument, type Scalar, YAMLMap, YAMLSeq } from 'yaml'
import { useT } from '@/app/prefs'
import { openrecord as or } from '@/ds/openrecord'
import { fetchChanged, fetchDiff, fetchFile, type LintProblem, lintFile } from '@/lib/api'
import { saveCaseFile } from './api'
import { formWords } from './words'
import { block, edit, inline, type Path, parseNode, pathAt } from './yamlEdit'
import './caseForm.css'

// CaseForm edits a case file (cases/<role>/<name>.yaml, by its path under evals/) as a typed form: its general
// fields, its world, its steps and their checks. Every change edits the YAML document in place (yamlEdit.ts), so
// the file's comments and the lines nobody touched stay as they were; eval lint checks the text as the person
// types, and a save goes through it again (saveCaseFile). The UI never commits.

type Kind = 'text' | 'area' | 'judge' | 'num' | 'bool' | 'list' | 'yaml'

// The properties of each aspect and the control they take (evals/README.md#case-files). A property the table
// does not know, or a value of a shape its control cannot show, is edited as one line of YAML.
const ASPECTS: Record<string, Record<string, Kind>> = {
  process: { ran: 'list', never: 'list', before: 'list', output: 'list', judge: 'judge', launched: 'text', read: 'text', never_edited: 'text', never_read: 'text' },
  files: { only_changed: 'list', unchanged: 'list', unchanged_during_step: 'list' },
  record: { path: 'text', new: 'bool', under: 'list', fields: 'yaml', mentions: 'list', not: 'list', exists: 'bool', unchanged: 'bool', unchanged_during_step: 'bool', count: 'num', judge: 'judge' },
  store: { valid: 'bool', no_hand_edits: 'bool', no_finding: 'list', actors: 'list', actor_kinds: 'list', checks: 'yaml', sandboxes: 'yaml', fields: 'yaml', count: 'num' },
  code: { path: 'text', mentions: 'list', not: 'list', times: 'num', judge: 'judge', checks: 'text', in: 'text' },
  run: { state: 'text', merge: 'text', plan: 'list', valid: 'bool', with_reason: 'bool', count: 'num' },
  task: { state: 'text', checks: 'yaml', files: 'list', with_reason: 'bool', count: 'num' },
  gap: { state: 'text', resolved_by: 'text', with_reason: 'bool', count: 'num' },
  compliance: { none: 'bool', record: 'text', in: 'text', last: 'yaml', ever: 'yaml' },
  guard: { denied: 'list', edits_refused: 'list', bash_writes_refused: 'list' },
  search: { kind: 'text', model: 'text', context_words: 'num', after: 'text', verdicts: 'yaml', all_verdicts: 'bool', marked: 'bool', count: 'num' },
  answer: { judge: 'judge', mentions: 'list', not: 'list', names: 'yaml' },
  conversation: { judge: 'judge' },
  found: { expect: 'yaml', ignore: 'list', outcome: 'yaml' },
}
// The fixtures under evals/fixtures/ (2026-12-18); the API lists none, so this list is kept by hand.
const FIXTURES = ['api-only', 'api-path-typo', 'api-web-folder', 'arch-linter', 'export-decisions', 'file-sharing', 'gateway-rate-limit', 'impact-chain', 'medicore', 'no-println', 'no-println-config', 'no-println-json-errors', 'openrecord-docs', 'order-lifecycle', 'payments-design', 'postgres-pgx', 'roadmap-waves', 'shop', 'two-decisions-two-checks', 'upload-actors', 'upload-body', 'upload-crossing', 'upload-flow', 'upload-load-test', 'upload-no-storage', 'upload-unannotated-test', 'wrapped-errors']
const MODELS = ['claude-opus-5-5', 'claude-sonnet-5-5', 'claude-haiku-5-5']
const EFFORTS = ['low', 'medium', 'high', 'xhigh', 'max']
const STEP_KEYS: Record<string, string[]> = { say: ['say'], talk: ['talk', 'until', 'max_turns'], ask: ['ask', 'with'], change: ['change'] }
const TYPES = ['say', 'talk', 'ask', 'change'] as const
const TOP = ['description', 'kind', 'trials', 'world', 'steps', 'expect', 'defaults', 'judge_model', 'agent_model', 'agent_effort']
const WORLD = ['fixture', 'protect', 'creds']
const UNSET = '\u0000unset'

const keyName = (p: Pair) => (isScalar(p.key) ? String(p.key.value) : String(p.key))
const startsWith = (p: Path, prefix: Path) => prefix.every((k, i) => String(p[i]) === String(k))
const withOptions = (list: string[], current: unknown) => (current != null && current !== '' && !list.includes(String(current)) ? [String(current), ...list] : list)

function defaultFor(kind: Kind, doc: Document) {
  if (kind === 'bool') return true
  if (kind === 'num') return 1
  if (kind === 'yaml') {
    const m = doc.createNode({}) as YAMLMap
    m.flow = true
    return m
  }
  return ''
}

// A text the person types into, given back to the document only when they leave it (Enter or blur): a list or a
// line of YAML is not valid half-typed.
function Draft({ value, onCommit, label, placeholder, area, mono = true, invalid }: { value: string; onCommit: (v: string) => boolean | void; label: string; placeholder?: string; area?: boolean; mono?: boolean; invalid?: string }) {
  const [draft, setDraft] = useState(value)
  const [bad, setBad] = useState(false)
  useEffect(() => {
    setDraft(value)
    setBad(false)
  }, [value])
  const commit = () => {
    if (draft === value) return
    setBad(onCommit(draft) === false)
  }
  const common = {
    value: draft,
    'aria-label': label,
    'aria-invalid': bad || undefined,
    placeholder,
    onChange: (e: { target: { value: string } }) => setDraft(e.target.value),
    onBlur: commit,
  }
  return (
    <>
      {area ? (
        <textarea className="or-input orc-ta or-mono-input" {...common} style={{ minHeight: 96 }} />
      ) : (
        <input className={mono ? 'or-input or-mono-input orc-in' : 'or-input orc-in'} type="text" {...common} onKeyDown={(e) => e.key === 'Enter' && commit()} />
      )}
      {bad && invalid ? <span className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{invalid}</span> : null}
    </>
  )
}

export function CaseForm({ path, onSaved }: { path: string; onSaved?: () => void }) {
  const t = useT(formWords)
  const qc = useQueryClient()
  const file = useQuery({ queryKey: ['file', path], queryFn: () => fetchFile(path) })
  const changed = useQuery({ queryKey: ['changed'], queryFn: fetchChanged })
  const [text, setText] = useState<string | null>(null)
  const [saved, setSaved] = useState({ text: '', hash: '' })
  const [justSaved, setJustSaved] = useState(false)
  const [problems, setProblems] = useState<LintProblem[]>([])
  const [linting, setLinting] = useState(false)
  const [lintError, setLintError] = useState('')
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<{ conflict: boolean; message: string } | null>(null)
  const [showYaml, setShowYaml] = useState(false)
  const [showDiff, setShowDiff] = useState(false)

  // The file as read: taken when nothing is being edited, or read again after a conflict.
  const loaded = file.data
  useEffect(() => {
    if (!loaded) return
    setText((cur) => (cur === null || cur === saved.text ? (loaded.content ?? '') : cur))
    setSaved((s) => (s.hash === loaded.hash ? s : { text: loaded.content ?? '', hash: loaded.hash }))
    // biome-ignore lint: only a new version of the file resets the form
  }, [loaded?.hash])

  // eval lint over the text as typed, a moment after the last change.
  useEffect(() => {
    if (text === null) return
    setLinting(true)
    const id = setTimeout(() => {
      lintFile(path, text)
        .then((p) => {
          setProblems(p)
          setLintError('')
        })
        .catch((e: Error) => setLintError(e.message))
        .finally(() => setLinting(false))
    }, 400)
    return () => clearTimeout(id)
  }, [text, path])

  const doc = useMemo(() => (text === null ? null : parseDocument(text)), [text])
  const placed = useMemo(() => (doc && text !== null ? problems.map((p) => ({ ...p, at: pathAt(doc, text, p.line) })) : []), [doc, text, problems])
  const gitPath = `evals/${path}`
  const isChanged = !!changed.data?.some((c) => c.path === gitPath)
  const diff = useQuery({ queryKey: ['diff', gitPath], queryFn: () => fetchDiff(gitPath), enabled: showDiff && isChanged })

  if (file.isPending) return <p className="body or-muted">{t.loading}</p>
  if (file.error) return <p className="body" style={{ color: 'var(--status-failed)' }}>{t.loadFailed}{file.error.message}</p>
  if (text === null || !doc) return null
  if (!isMap(doc.contents)) return <p className="body" style={{ color: 'var(--status-failed)' }}>{t.notMap}</p>

  const change = (fn: (d: Document) => void) => {
    setText(edit(text, fn))
    setJustSaved(false)
    setSaveError(null)
  }
  const node = (p: Path) => doc.getIn(p, true) as Node | undefined
  const scalar = (p: Path) => {
    const n = node(p)
    return isScalar(n) ? n.value : undefined
  }
  const problemsAt = (p: Path) => placed.filter((x) => x.at && startsWith(x.at, p))
  const set = (p: Path, v: unknown) => change((d) => d.setIn(p, v))
  const unset = (p: Path) => change((d) => d.deleteIn(p))

  // One control, by kind, at a path of the document.
  const control = (kind: Kind, p: Path, label: string, opts: { placeholder?: string } = {}): ReactNode => {
    const n = node(p)
    const v = isScalar(n) ? n.value : undefined
    if (kind === 'list' && n != null && !isScalar(n) && !(isSeq(n) && n.items.every(isScalar))) kind = 'yaml'
    if (kind !== 'list' && kind !== 'yaml' && n != null && !isScalar(n)) kind = 'yaml'
    switch (kind) {
      case 'bool':
        return (
          <button type="button" className="orc-sw" role="switch" aria-checked={!!v} aria-label={label} onClick={() => set(p, !v)}>
            <span />
          </button>
        )
      case 'num':
        return (
          <div style={{ maxWidth: 120 }}>
            <Draft
              value={v == null ? '' : String(v)}
              label={label}
              onCommit={(s) => {
                if (s.trim() === '') return void unset(p)
                const k = Number.parseInt(s, 10)
                if (Number.isNaN(k)) return false
                set(p, k)
              }}
            />
          </div>
        )
      case 'area':
        return <textarea className="or-input orc-ta" value={v == null ? '' : String(v)} onChange={(e) => set(p, e.target.value)} aria-label={label} />
      case 'judge':
        return (
          <div className="orc-judge">
            <or.Icon name="gavel" size={12} />
            <textarea className="or-input orc-ta" value={v == null ? '' : String(v)} onChange={(e) => set(p, e.target.value)} placeholder={t.fJudgePh} aria-label={label} />
          </div>
        )
      case 'list': {
        const shown = isSeq(n) ? n.items.map((x) => String((x as Scalar).value)).join(', ') : v == null ? '' : String(v)
        return (
          <Draft
            value={shown}
            label={label}
            placeholder={t.fListPh}
            onCommit={(s) => {
              const items = s.split(',').map((x) => x.trim()).filter(Boolean)
              change((d) => {
                if (items.length === 1 && !isSeq(n)) return void d.setIn(p, items[0])
                const seq = d.createNode(items) as YAMLSeq
                seq.flow = isSeq(n) ? !!n.flow : true
                d.setIn(p, seq)
              })
            }}
          />
        )
      }
      case 'yaml':
        return (
          <Draft
            value={inline(n)}
            label={label}
            placeholder={t.fYamlPh}
            invalid={t.badYaml}
            onCommit={(s) => {
              const parsed = parseNode(s)
              if (!parsed) return false
              set(p, parsed)
            }}
          />
        )
      default:
        return <input className="or-input or-mono-input orc-in" type="text" value={v == null ? '' : String(v)} onChange={(e) => set(p, e.target.value)} placeholder={opts.placeholder} aria-label={label} />
    }
  }

  const Problems = ({ at }: { at: Path }) => {
    const list = problemsAt(at)
    return list.length ? (
      <>
        {list.map((x, i) => (
          <span key={i} className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{x.message}</span>
        ))}
      </>
    ) : null
  }
  const row = (label: string, help: string | undefined, at: Path, ctl: ReactNode, key?: string) => (
    <div className="orc-f" key={key ?? at.join('.')}>
      <span className="orc-fl">{label}{help ? <span className="orc-fh">{help}</span> : null}</span>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 4, minWidth: 0 }}>
        {ctl}
        <Problems at={at} />
      </div>
    </div>
  )
  const select = (label: string, options: { value: string; label: string }[], current: string, onPick: (v: string) => void) => (
    <select className="or-input orc-in" value={current} onChange={(e) => onPick(e.target.value)} aria-label={label}>
      {options.map((o) => (
        <option key={o.value} value={o.value}>{o.label}</option>
      ))}
    </select>
  )
  const opts = (list: string[]) => list.map((v) => ({ value: v, label: v }))

  // ---- general ----
  const effort = scalar(['agent_effort'])
  const general = [
    row(t.desc, t.descH, ['description'], control('area', ['description'], t.desc)),
    row(t.kind, t.kindH, ['kind'], select(t.kind, opts(withOptions(['regression', 'capability'], scalar(['kind']))), String(scalar(['kind']) ?? ''), (v) => set(['kind'], v))),
    row(t.trials, t.trialsH, ['trials'], control('num', ['trials'], t.trials)),
    row(t.model, undefined, ['agent_model'], select(t.model, [{ value: UNSET, label: t.unset }, ...opts(withOptions(MODELS, scalar(['agent_model'])))], scalar(['agent_model']) == null ? UNSET : String(scalar(['agent_model'])), (v) => (v === UNSET ? unset(['agent_model']) : set(['agent_model'], v)))),
    row(t.effort, t.effortH, ['agent_effort'], select(t.effort, [{ value: UNSET, label: t.unset }, { value: '', label: t.effortDefault }, ...opts(withOptions(EFFORTS, effort))], effort == null ? UNSET : String(effort), (v) => (v === UNSET ? unset(['agent_effort']) : set(['agent_effort'], v)))),
    row(t.judgeModel, undefined, ['judge_model'], select(t.judgeModel, [{ value: UNSET, label: t.unset }, ...opts(withOptions(MODELS, scalar(['judge_model'])))], scalar(['judge_model']) == null ? UNSET : String(scalar(['judge_model'])), (v) => (v === UNSET ? unset(['judge_model']) : set(['judge_model'], v)))),
    row(t.defaults, t.defaultsH, ['defaults'], (
      <button type="button" className="orc-sw" role="switch" aria-checked={scalar(['defaults']) !== false} aria-label={t.defaults} onClick={() => (scalar(['defaults']) === false ? unset(['defaults']) : set(['defaults'], false))}>
        <span />
      </button>
    )),
  ]

  // ---- world ----
  const world = node(['world'])
  const worldMap = isMap(world) ? world : null
  const fixture = scalar(['world', 'fixture'])
  const worldExtra = worldMap ? worldMap.items.map(keyName).filter((k) => !WORLD.includes(k)) : []
  const pickFixture = (v: string) =>
    change((d) => {
      if (!v) {
        if (worldExtra.length) d.deleteIn(['world', 'fixture'])
        else d.delete('world')
        return
      }
      if (worldMap) d.setIn(['world', 'fixture'], v)
      else {
        const m = d.createNode({ fixture: v }) as YAMLMap
        m.flow = true
        d.set('world', m)
      }
    })
  const worldBool = (k: string, label: string, help: string) =>
    row(label, help, ['world', k], (
      <button type="button" className="orc-sw" role="switch" aria-checked={scalar(['world', k]) === true} aria-label={label} disabled={!worldMap} onClick={() => (scalar(['world', k]) === true ? unset(['world', k]) : set(['world', k], true))}>
        <span />
      </button>
    ))
  const worldRows = [
    row(t.fixture, t.fixtureH, ['world', 'fixture'], select(t.fixture, [{ value: '', label: t.noWorld }, ...opts(withOptions(FIXTURES, fixture))], String(fixture ?? ''), pickFixture)),
    worldBool('protect', t.protect, t.protectH),
    worldBool('creds', t.creds, t.credsH),
  ]

  // ---- checks ----
  const checks = (at: Path, isFinal: boolean) => {
    const seq = node(at)
    const items = isSeq(seq) ? seq.items : []
    const add = () =>
      change((d) => {
        const fresh = d.createNode(isFinal ? { must: { record: { new: true } } } : { must: { answer: { judge: '' } } })
        const cur = d.getIn(at, true)
        if (isSeq(cur) && !(cur.flow && cur.items.length === 0)) cur.items.push(fresh)
        else d.setIn(at, d.createNode([fresh.toJSON()]))
      })
    const remove = (ci: number) =>
      change((d) => {
        const cur = d.getIn(at, true)
        if (isSeq(cur) && cur.items.length === 1) {
          if (isFinal) {
            const empty = new YAMLSeq()
            empty.flow = true
            d.setIn(at, empty)
          } else d.deleteIn(at)
        } else d.deleteIn([...at, ci])
      })
    return (
      <>
        {items.map((it, ci) => {
          const p = [...at, ci]
          const typed = isMap(it) && it.items.length === 1 && ['must', 'score'].includes(keyName(it.items[0])) && isMap(it.items[0].value) && (it.items[0].value as YAMLMap).items.length === 1 && isMap((it.items[0].value as YAMLMap).items[0].value) && keyName((it.items[0].value as YAMLMap).items[0]) !== 'any'
          if (!typed) {
            return (
              <div className="orc-chk" key={ci}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)' }}>
                  <span className="orc-fh" style={{ flex: 1 }}>{t.rawCheck}</span>
                  <button type="button" className="orc-ic" onClick={() => remove(ci)} aria-label={t.fRemoveCheck}>×</button>
                </div>
                <Draft area value={block(it)} label={t.rawCheck} invalid={t.badYaml} onCommit={(s) => { const n = parseNode(s); if (!n) return false; set(p, n) }} />
                <Problems at={p} />
              </div>
            )
          }
          const wPair = (it as YAMLMap).items[0] as Pair
          const weight = keyName(wPair)
          const aPair = (wPair.value as YAMLMap).items[0] as Pair
          const aspect = keyName(aPair)
          const props = aPair.value as YAMLMap
          const types = ASPECTS[aspect] ?? {}
          const used = props.items.map(keyName)
          const ap = [...p, weight, aspect]
          return (
            <div className="orc-chk" key={ci}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
                <div className="orc-seg" role="radiogroup" aria-label={t.fWeight}>
                  {(['must', 'score'] as const).map((w) => (
                    <button key={w} type="button" role="radio" aria-checked={weight === w} title={t[w]} onClick={() => change((d) => { ((d.getIn(p, true) as YAMLMap).items[0].key as Scalar).value = w })}>{w}</button>
                  ))}
                </div>
                <div style={{ flex: 1, minWidth: 140 }}>
                  {select(t.aspect, opts(withOptions(Object.keys(ASPECTS), aspect)), aspect, (v) =>
                    change((d) => {
                      const first = Object.keys(ASPECTS[v] ?? {})[0] ?? 'judge'
                      d.setIn([...p, weight], d.createNode({ [v]: { [first]: defaultFor(ASPECTS[v]?.[first] ?? 'text', d) } }))
                    }),
                  )}
                </div>
                <button type="button" className="orc-ic" onClick={() => remove(ci)} aria-label={t.fRemoveCheck}>×</button>
              </div>
              {props.items.map((pr) => {
                const k = keyName(pr)
                const kind: Kind = types[k] ?? 'yaml'
                return (
                  <div className="orc-prop" key={k}>
                    {select(t.property, opts(withOptions(Object.keys(types).filter((x) => x === k || !used.includes(x)), k)), k, (nk) =>
                      change((d) => {
                        const m = d.getIn(ap, true) as YAMLMap
                        const i = m.items.findIndex((x) => keyName(x) === k)
                        m.items.splice(i, 1, d.createPair(nk, defaultFor(types[nk] ?? 'text', d)))
                      }),
                    )}
                    <div style={{ minWidth: 0, display: 'flex', flexDirection: 'column', gap: 4 }}>
                      {control(kind, [...ap, k], `${aspect}.${k}`)}
                      <Problems at={[...ap, k]} />
                    </div>
                    <button type="button" className="orc-ic" onClick={() => unset([...ap, k])} aria-label={t.fRemoveProp}>×</button>
                  </div>
                )
              })}
              {Object.keys(types).some((x) => !used.includes(x)) && (
                <button type="button" className="orc-add" onClick={() => { const free = Object.keys(types).find((x) => !used.includes(x))!; change((d) => d.setIn([...ap, free], defaultFor(types[free], d))) }}>{t.fAddProp}</button>
              )}
              <Problems at={[...ap]} />
            </div>
          )
        })}
        <button type="button" className="orc-add" onClick={add}>{t.fAddCheck}</button>
      </>
    )
  }

  // ---- steps ----
  const stepsNode = node(['steps'])
  const steps = isSeq(stepsNode) ? stepsNode.items : []
  const typeLabel: Record<string, string> = { say: t.tSay, talk: t.tTalk, ask: t.tAsk, change: t.tChange }
  const stepBlocks = steps.map((s, si) => {
    const p: Path = ['steps', si]
    const m = isMap(s) ? s : null
    const keys = m ? m.items.map(keyName) : []
    const type = TYPES.find((ty) => keys.includes(ty))
    const move = (to: number) =>
      change((d) => {
        const seq = d.get('steps', true) as YAMLSeq
        const [x] = seq.items.splice(si, 1)
        seq.items.splice(to, 0, x)
      })
    const pickType = (ty: string) =>
      change((d) => {
        const item = d.getIn(p, true) as YAMLMap
        for (const k of type ? STEP_KEYS[type] : []) item.delete(k)
        const fresh = ty === 'change' ? Object.assign(d.createNode({ file: '', replace: '', with: '' }) as YAMLMap, { flow: true }) : ''
        const at = item.items.findIndex((x) => keyName(x) === 'id')
        item.items.splice(at + 1, 0, d.createPair(ty, fresh))
      })
    const fields: ReactNode[] = []
    if (m && type) {
      fields.push(row(t.id, t.idH, [...p, 'id'], control('text', [...p, 'id'], t.id)))
      if (type === 'say') fields.push(row(t.say, t.sayH, [...p, 'say'], control('area', [...p, 'say'], t.say)))
      if (type === 'talk') {
        fields.push(row(t.talk, t.talkH, [...p, 'talk'], control('area', [...p, 'talk'], t.talk)))
        fields.push(row(t.until, t.untilH, [...p, 'until'], control('text', [...p, 'until'], t.until)))
        fields.push(row(t.maxTurns, t.maxTurnsH, [...p, 'max_turns'], control('num', [...p, 'max_turns'], t.maxTurns)))
      }
      if (type === 'ask') {
        fields.push(row(t.ask, t.askH, [...p, 'ask'], control('text', [...p, 'ask'], t.ask)))
        fields.push(row(t.with, t.withH, [...p, 'with'], control('yaml', [...p, 'with'], t.with)))
      }
      if (type === 'change') {
        const c = [...p, 'change']
        if (isMap(node(c))) {
          fields.push(row(t.file, t.fileH, [...c, 'file'], control('text', [...c, 'file'], t.file)))
          fields.push(row(t.replace, undefined, [...c, 'replace'], control('area', [...c, 'replace'], t.replace)))
          fields.push(row(t.withText, undefined, [...c, 'with'], control('area', [...c, 'with'], t.withText)))
          fields.push(row(t.commit, undefined, [...c, 'commit'], control('bool', [...c, 'commit'], t.commit)))
        } else fields.push(row(t.file, undefined, c, control('yaml', c, t.file)))
      }
    }
    return (
      <div className="orc-card2" key={si}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
          <span className="or-mono-sm" style={{ fontWeight: 500 }}>{t.step(si + 1)}</span>
          {m && (
            <div className="orc-seg" role="radiogroup" aria-label={t.fStepType}>
              {TYPES.map((ty) => (
                <button key={ty} type="button" role="radio" aria-checked={type === ty} title={typeLabel[ty]} onClick={() => type !== ty && pickType(ty)}>{ty}</button>
              ))}
            </div>
          )}
          <span style={{ flex: 1 }} />
          <button type="button" className="orc-ic" onClick={() => move(si - 1)} disabled={si === 0} aria-label={t.fUp}>↑</button>
          <button type="button" className="orc-ic" onClick={() => move(si + 1)} disabled={si === steps.length - 1} aria-label={t.fDown}>↓</button>
          <button type="button" className="orc-ic" onClick={() => unset(p)} aria-label={t.fRemoveStep}>×</button>
        </div>
        {m && type ? (
          <>
            {fields}
            <span className="orc-fl" style={{ paddingTop: 4 }}>{t.checks}</span>
            {checks([...p, 'expect'], false)}
          </>
        ) : (
          <>
            <span className="orc-fh">{t.rawStep}</span>
            <Draft area value={block(s)} label={t.rawStep} invalid={t.badYaml} onCommit={(v) => { const n = parseNode(v); if (!n) return false; set(p, n) }} />
            <Problems at={p} />
          </>
        )}
      </div>
    )
  })

  const topExtra = (doc.contents as YAMLMap).items.map(keyName).filter((k) => !TOP.includes(k))
  const dirty = text !== saved.text
  const marks = Object.fromEntries(problems.map((x) => [x.line, { type: 'error', text: x.message }]))
  const save = async () => {
    setSaving(true)
    try {
      const r = await saveCaseFile(path, text, saved.hash)
      if (r.ok) {
        setSaved({ text, hash: r.file.hash })
        setJustSaved(true)
        qc.setQueryData(['file', path], { ...r.file, content: text })
        qc.invalidateQueries({ queryKey: ['changed'] })
        qc.invalidateQueries({ queryKey: ['diff', gitPath] })
        onSaved?.()
      } else if (r.status === 422) setProblems(r.problems)
      else setSaveError({ conflict: r.status === 409, message: r.error })
    } catch (e) {
      setSaveError({ conflict: false, message: (e as Error).message })
    } finally {
      setSaving(false)
    }
  }
  const reload = async () => {
    const f = await qc.fetchQuery({ queryKey: ['file', path], queryFn: () => fetchFile(path), staleTime: 0 })
    setSaved({ text: f.content ?? '', hash: f.hash })
    setText(f.content ?? '')
    setSaveError(null)
  }
  const unplaced = problems
  const changedFiles = (changed.data ?? []).filter((c) => c.path.startsWith('evals/'))

  return (
    <div className="orc-form" aria-label={t.aria}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 'var(--space-2)' }}>
        <span className="or-mono-xs" style={{ color: 'var(--ink-muted)' }}>{gitPath}</span>
        <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{justSaved && !dirty ? t.saved : dirty ? t.unsaved : ''}</span>
      </div>

      <div className="orc-fs">
        <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.fGeneral}</span>
        {general}
        {topExtra.length > 0 && <span className="orc-fh">{t.kept(topExtra.join(', '))}</span>}
      </div>

      <div className="orc-fs">
        <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.fWorld}</span>
        {worldRows}
        {worldExtra.length > 0 && <span className="orc-fh">{t.kept(worldExtra.map((k) => `world.${k}`).join(', '))}</span>}
      </div>

      <div className="orc-fs">
        <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.fSteps}</span>
        {stepBlocks}
        <div className="orc-card2">
          <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)' }}>
            <span className="or-mono-sm" style={{ fontWeight: 500 }}>{t.final}</span>
          </div>
          <span className="orc-fl" style={{ paddingTop: 4 }}>{t.finalChecks}</span>
          {checks(['expect'], true)}
        </div>
        <button type="button" className="orc-add" style={{ alignSelf: 'flex-start' }} onClick={() => change((d) => {
          const fresh = d.createNode({ id: `step-${steps.length + 1}`, say: '' })
          const cur = d.get('steps', true)
          if (isSeq(cur)) cur.items.push(fresh)
          else d.set('steps', d.createNode([fresh.toJSON()]))
        })}>{t.fAddStep}</button>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)' }}>
          <or.StatusBadge status={linting ? 'running' : lintError ? 'unknown' : problems.length ? 'failing' : 'passing'} label="eval lint" />
          <span className="body-sm" style={{ color: 'var(--ink-muted)' }}>
            {linting ? t.linting : lintError ? t.lintFailed + lintError : problems.length ? t.lintFix(problems.length) : t.lintOk}
          </span>
        </div>
        {unplaced.map((x, i) => (
          <span key={i} className="or-mono-xs" style={{ color: 'var(--status-failed)' }}>{t.atLine(x.line)} · {x.message}</span>
        ))}
      </div>
      <button type="button" className="orc-add" onClick={() => setShowYaml(!showYaml)} aria-expanded={showYaml} style={{ alignSelf: 'flex-start' }}>{showYaml ? t.hideYaml : t.showYaml}</button>
      {showYaml && <or.CodeBlock title={path.split('/').pop()} language="yaml" code={text} marks={marks} />}

      <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)', paddingTop: 'var(--space-3)', borderTop: '1px solid var(--line)' }}>
        <span className="eyebrow" style={{ color: 'var(--ink-faint)' }}>{t.eChanged}</span>
        {changedFiles.length === 0 && <span className="or-mono-xs" style={{ color: 'var(--ink-faint)' }}>{t.eNone}</span>}
        {changedFiles.map((f) => (
          <span key={f.path} className="or-mono-xs" style={{ color: f.path === gitPath ? 'var(--ink)' : 'var(--ink-muted)' }}>{f.status} {f.path.replace(/^evals\//, '')}</span>
        ))}
        {isChanged && (
          <button type="button" className="orc-add" onClick={() => setShowDiff(!showDiff)} aria-expanded={showDiff} style={{ alignSelf: 'flex-start' }}>{showDiff ? t.hideDiff : t.showDiff}</button>
        )}
        {showDiff && isChanged && diff.data && (diff.data.diff ? <or.InlineDiff file={gitPath} lines={diffLines(diff.data.diff)} /> : <span className="caption">{t.noDiff}</span>)}
        <span className="caption" style={{ color: 'var(--ink-faint)' }}>{t.eNoCommit}</span>
      </div>

      {saveError && (
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
          <span className="body-sm" style={{ color: 'var(--status-failed)' }}>{saveError.conflict ? t.conflict : t.saveFailed + saveError.message}</span>
          {saveError.conflict && <or.Button variant="ghost" size="sm" onClick={reload}>{t.reload}</or.Button>}
        </div>
      )}
      <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 'var(--space-2)', paddingTop: 'var(--space-4)', marginTop: 'auto', borderTop: '1px solid var(--line)' }}>
        <or.Button variant="ghost" onClick={() => { setText(saved.text); setSaveError(null) }} disabled={!dirty}>{t.eDiscard}</or.Button>
        <or.Button variant="primary" disabled={!dirty || problems.length > 0 || linting || saving} onClick={save}>{saving ? t.eSaving : t.eSave}</or.Button>
      </div>
    </div>
  )
}

// diffLines turns git's unified diff into the lines InlineDiff draws, with the new file's line numbers.
function diffLines(diff: string) {
  const out: { type: 'add' | 'del' | 'ctx'; n?: number; text: string }[] = []
  let n = 0
  for (const l of diff.split('\n')) {
    const h = /^@@ -\d+(?:,\d+)? \+(\d+)/.exec(l)
    if (h) {
      n = Number(h[1])
      out.push({ type: 'ctx', text: l })
      continue
    }
    if (l.startsWith('+++') || l.startsWith('---') || l.startsWith('diff ') || l.startsWith('index ')) continue
    if (l.startsWith('+')) out.push({ type: 'add', n: n++, text: l.slice(1) })
    else if (l.startsWith('-')) out.push({ type: 'del', text: l.slice(1) })
    else if (l.startsWith(' ')) out.push({ type: 'ctx', n: n++, text: l.slice(1) })
  }
  return out
}
