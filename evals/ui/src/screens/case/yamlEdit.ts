import { Document, isCollection, isMap, isPair, isScalar, isSeq, type Node, type Pair, parseDocument, visit, YAMLMap, YAMLSeq } from 'yaml'

// Editing a case file through its YAML document without rewriting what was not edited.
//
// `yaml` keeps comments, but printing a whole document refolds every long scalar and pads every flow collection,
// so a save would rewrite lines the person never touched. edit() applies a change to a parsed copy, compares it
// with the text as it was, and replaces only the lines of the pairs and sequence items that differ, printed by
// `yaml` at their own indentation. When a change cannot be placed that way, the enclosing pair or item is
// printed whole; at worst, the document.

export type Path = (string | number)[]
type Edit = { start: number; end: number; text: string }

const PRINT = { flowCollectionPadding: false } as const

function print(node: unknown, width: number): string {
  const d = new Document()
  d.contents = node as Node
  return d.toString({ ...PRINT, lineWidth: Math.max(40, width) }).replace(/\n$/, '')
}
const same = (a: unknown, b: unknown) => print(a, 120) === print(b, 120)

const lineStart = (text: string, at: number) => text.lastIndexOf('\n', at - 1) + 1
function lineEnd(text: string, at: number) {
  if (at > 0 && text[at - 1] === '\n') return at
  const n = text.indexOf('\n', at)
  return n < 0 ? text.length : n + 1
}
const onlySpaces = (s: string) => /^\s*$/.test(s)

// What a pair or item occupies: from its first character to the end of its last line.
function rangeOf(text: string, first: number, node: Node | null | undefined, fallbackEnd: number) {
  const end = node?.range ? node.range[2] : fallbackEnd
  return { start: first, end: lineEnd(text, Math.max(first, end)) }
}

// The text that replaces a pair or an item starting at `start`: its first line in place, the next ones indented.
function placed(text: string, start: number, printed: string) {
  const col = start - lineStart(text, start)
  const pad = ' '.repeat(col)
  return `${printed.split('\n').map((l, i) => (i === 0 || l === '' ? l : pad + l)).join('\n')}\n`
}

function pairText(text: string, start: number, pair: Pair) {
  const m = new YAMLMap()
  m.items.push(pair)
  return placed(text, start, print(m, 120 - (start - lineStart(text, start))))
}
function itemText(text: string, start: number, item: unknown) {
  const s = new YAMLSeq()
  s.items.push(item)
  return placed(text, start, print(s, 120 - (start - lineStart(text, start))))
}

const keyOf = (p: Pair) => (isScalar(p.key) ? String(p.key.value) : String(p.key))
const keyStart = (p: Pair) => (p.key && (p.key as Node).range ? (p.key as Node).range![0] : -1)

// diff returns the edits that turn a into b, or null when a must be replaced whole by its parent.
function diff(text: string, a: unknown, b: unknown): Edit[] | null {
  if (same(a, b)) return []
  if (isMap(a) && isMap(b) && !a.flow && !b.flow && a.items.length) return diffMap(text, a, b)
  if (isSeq(a) && isSeq(b) && !a.flow && !b.flow && a.items.length) return diffSeq(text, a, b)
  return null
}

function diffMap(text: string, a: YAMLMap, b: YAMLMap): Edit[] | null {
  const out: Edit[] = []
  const bKeys = new Set(b.items.map(keyOf))
  for (const pa of a.items) {
    const start = keyStart(pa)
    if (start < 0) return null
    if (bKeys.has(keyOf(pa))) continue
    if (!onlySpaces(text.slice(lineStart(text, start), start))) return null // first pair of an item: the item goes whole
    const r = rangeOf(text, lineStart(text, start), pa.value as Node, start)
    out.push({ start: r.start, end: r.end, text: '' })
  }
  let last = a.items[a.items.length - 1]
  for (const pb of b.items) {
    const pa = a.items.find((p) => keyOf(p) === keyOf(pb))
    if (!pa) {
      const ks = keyStart(a.items[0])
      const anchor = rangeOf(text, keyStart(last), last.value as Node, keyStart(last))
      const col = ks - lineStart(text, ks)
      const printed = pairText(text, ks, pb).split('\n').map((l, i) => (i === 0 && l ? ' '.repeat(col) + l : l)).join('\n')
      out.push({ start: anchor.end, end: anchor.end, text: printed })
      continue
    }
    last = pa
    if (same(pa.value, pb.value)) continue
    const inner = isMap(pa.value) || isSeq(pa.value) ? diff(text, pa.value, pb.value) : null
    if (inner) {
      out.push(...inner)
      continue
    }
    const start = keyStart(pa)
    const r = rangeOf(text, start, pa.value as Node, start)
    out.push({ start: r.start, end: r.end, text: pairText(text, start, pb) })
  }
  return out
}

function itemStart(text: string, item: Node) {
  const at = item.range ? item.range[0] : -1
  if (at < 0) return -1
  const dash = text.lastIndexOf('-', at)
  return dash >= lineStart(text, at) ? dash : at
}

function diffSeq(text: string, a: YAMLSeq, b: YAMLSeq): Edit[] | null {
  const out: Edit[] = []
  const replace = (ia: number, nb: unknown) => {
    const start = itemStart(text, a.items[ia] as Node)
    if (start < 0) return false
    const r = rangeOf(text, start, a.items[ia] as Node, start)
    out.push({ start: r.start, end: r.end, text: itemText(text, start, nb) })
    return true
  }
  if (a.items.length === b.items.length) {
    for (let i = 0; i < a.items.length; i++) {
      if (same(a.items[i], b.items[i])) continue
      const inner = diff(text, a.items[i], b.items[i])
      if (inner) out.push(...inner)
      else if (!replace(i, b.items[i])) return null
    }
    return out
  }
  if (b.items.length === a.items.length - 1) {
    for (let k = 0; k < a.items.length; k++) {
      const rest = a.items.filter((_, i) => i !== k)
      if (rest.every((x, i) => same(x, b.items[i]))) {
        const start = itemStart(text, a.items[k] as Node)
        if (start < 0 || !onlySpaces(text.slice(lineStart(text, start), start))) return null
        const r = rangeOf(text, lineStart(text, start), a.items[k] as Node, start)
        return [{ start: r.start, end: r.end, text: '' }]
      }
    }
    return null
  }
  if (b.items.length === a.items.length + 1 && a.items.every((x, i) => same(x, b.items[i]))) {
    const lastItem = a.items[a.items.length - 1] as Node
    const start = itemStart(text, lastItem)
    if (start < 0) return null
    const r = rangeOf(text, start, lastItem, start)
    const col = start - lineStart(text, start)
    const printed = itemText(text, start, b.items[b.items.length - 1])
    return [{ start: r.end, end: r.end, text: ' '.repeat(col) + printed }]
  }
  return null
}

// edit applies change to the document of text and returns the new text, changed only where the document changed.
export function edit(text: string, change: (doc: Document) => void): string {
  const before = parseDocument(text)
  const after = parseDocument(text)
  change(after)
  const edits = diff(text, before.contents, after.contents)
  if (!edits) return after.toString({ ...PRINT, lineWidth: 120 })
  let out = text
  for (const e of [...edits].sort((x, y) => y.start - x.start || y.end - x.end)) out = out.slice(0, e.start) + e.text + out.slice(e.end)
  return out
}

// pathAt is the path of the deepest node of doc at a 1-based line of its text, for placing a lint problem.
export function pathAt(doc: Document, text: string, line: number): Path | null {
  let off = 0
  for (let i = 1; i < line; i++) {
    const n = text.indexOf('\n', off)
    if (n < 0) return null
    off = n + 1
  }
  const nl = text.indexOf('\n', off)
  const lineEndAt = nl < 0 ? text.length : nl
  let best: Path | null = null
  const inside = (n: unknown, s: number) => {
    const r = (n as Node)?.range
    return r ? s <= lineEndAt && r[2] > off : false
  }
  const walk = (node: unknown, path: Path) => {
    if (isMap(node)) {
      for (const p of node.items) {
        if (!isPair(p)) continue
        const ks = keyStart(p)
        if (ks < 0) continue
        const k = keyOf(p)
        if (ks <= lineEndAt && (inside(p.value, ks) || (ks >= off && ks < lineEndAt))) {
          best = [...path, k]
          walk(p.value, [...path, k])
        }
      }
    } else if (isSeq(node)) {
      node.items.forEach((it, i) => {
        if (inside(it, (it as Node).range?.[0] ?? Infinity)) {
          best = [...path, i]
          walk(it, [...path, i])
        }
      })
    }
  }
  walk(doc.contents, [])
  return best
}

// inline is a node printed on one line, as the form shows a mapping value ({status: accepted}).
export function inline(node: unknown): string {
  if (node == null) return ''
  const copy = isCollection(node) ? node.clone() : node
  if (isCollection(copy)) {
    copy.flow = true
    visit(copy, { Collection: (_, c) => void (c.flow = true) })
  }
  return print(copy, 100000)
}

// block is a node printed as the file would print it, for a check or step the form edits as YAML.
export const block = (node: unknown): string => (node == null ? '' : print(node, 120))

// parseNode reads what the person typed as YAML: the node, or null when it is not valid.
export function parseNode(text: string): Node | null {
  const d = parseDocument(text)
  if (d.errors.length) return null
  return (d.contents as Node) ?? null
}
