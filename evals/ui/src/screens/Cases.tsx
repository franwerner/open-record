import { useQuery } from '@tanstack/react-query'
import {
  type ColumnDef,
  createSortedRowModel,
  rowSortingFeature,
  sortFns,
  tableFeatures,
  useTable,
} from '@tanstack/react-table'
import { ArrowDown, ArrowUp } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Sparkline } from '@/components/Sparkline'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { type CaseRow, fetchCases, type Status } from '@/lib/api'

const features = tableFeatures({
  rowSortingFeature,
  sortedRowModel: createSortedRowModel(),
  sortFns,
})

const severity: Record<Status, number> = { failing: 0, unstable: 1, passing: 2, never: 3 }
const statusLabel: Record<Status, string> = {
  failing: 'failed',
  unstable: 'unstable',
  passing: 'passed',
  never: 'never ran',
}

const columns: ColumnDef<typeof features, CaseRow>[] = [
  {
    id: 'status',
    header: 'Status',
    accessorFn: (c) => severity[c.status],
    cell: ({ row }) => <Badge variant={row.original.status}>{statusLabel[row.original.status]}</Badge>,
  },
  {
    id: 'case',
    header: 'Case',
    accessorFn: (c) => `${c.role}/${c.name}`,
    cell: ({ row }) => {
      const c = row.original
      // Descriptions open with the case's name ("draft-review: …"), shown already.
      const what = c.error ?? c.description.replace(new RegExp(`^${c.name}:\\s*`), '')
      return (
        <div className="max-w-[28rem]" title={what}>
          <div className="flex items-baseline gap-2">
            <span className="font-medium">{c.name}</span>
            <span className="text-xs text-ink/45">{c.role}</span>
            {c.kind === 'capability' && <span className="text-xs text-ink/45">· capability</span>}
          </div>
          <div className={`truncate text-xs ${c.error ? 'text-seal' : 'text-ink/55'}`}>{what}</div>
        </div>
      )
    },
  },
  {
    id: 'trend',
    header: 'Trend',
    enableSorting: false,
    cell: ({ row }) => <Sparkline points={row.original.trend} />,
  },
  {
    id: 'agent',
    header: 'Agent',
    accessorFn: (c) => c.last?.agent_model || undefined,
    sortUndefined: 'last',
    cell: ({ row }) => {
      const l = row.original.last
      if (!l || !l.agent_model) return <Muted />
      const effort = l.agent_effort === null ? 'effort ?' : l.agent_effort || 'default effort'
      return (
        <span
          className="text-xs"
          title={`model: ${l.agent_model}\neffort: ${l.agent_effort === null ? 'not kept by this run' : l.agent_effort || "Claude Code's default"}\nmodels in the transcripts: ${l.models.join(', ')}`}
        >
          {l.agent_model.replace(/^claude-/, '')}
          <span className={l.agent_effort === null ? 'ml-1.5 text-warn' : 'ml-1.5 text-ink/45'}>{effort}</span>
        </span>
      )
    },
  },
  {
    id: 'passk',
    header: 'pass^k',
    accessorFn: (c) => (c.last?.passk_of ? c.last.passk_got! / c.last.passk_of : undefined),
    sortUndefined: 'last',
    cell: ({ row }) => {
      const l = row.original.last
      if (!l || l.passk_of === null) return <Muted />
      return (
        <span className="font-mono text-xs tabular-nums">
          {l.passk_got} of {l.passk_of}
          {l.k !== null && <span className="text-ink/45"> · k={l.k}</span>}
        </span>
      )
    },
  },
  {
    id: 'trials',
    header: 'Trials passed',
    accessorFn: (c) => (c.last?.trials ? c.last.trials_passed! / c.last.trials : undefined),
    sortUndefined: 'last',
    cell: ({ row }) => {
      const l = row.original.last
      if (!l || l.trials === null) return <Muted />
      return (
        <span className="font-mono text-xs tabular-nums">
          {l.trials_passed} of {l.trials}
        </span>
      )
    },
  },
  {
    id: 'cost',
    header: 'Cost (API price)',
    accessorFn: (c) => c.last?.cost_usd ?? undefined,
    sortUndefined: 'last',
    cell: ({ row }) => {
      const cost = row.original.last?.cost_usd
      if (cost == null) return <Muted />
      return <span className="font-mono text-xs tabular-nums">${cost.toFixed(2)}</span>
    },
  },
  {
    id: 'date',
    header: 'Last run',
    accessorFn: (c) => c.last?.date,
    sortUndefined: 'last',
    cell: ({ row }) => {
      const l = row.original.last
      if (!l) return <Muted />
      return (
        <span className="text-xs" title={`${l.date}\n${l.version}\n${row.original.runs} recorded runs`}>
          {formatDate(l.date)}
          <span className="ml-1.5 text-ink/45">{l.version.replace(/-dirty$/, '*')}</span>
        </span>
      )
    },
  },
]

function Muted() {
  return <span className="text-xs text-ink/30">—</span>
}

function formatDate(iso: string) {
  const d = new Date(iso)
  return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

type Only = 'all' | 'failing' | 'unstable'

export function Cases() {
  const { data, error, isPending } = useQuery({ queryKey: ['cases'], queryFn: fetchCases })
  const [role, setRole] = useState('all')
  const [only, setOnly] = useState<Only>('all')

  const roles = useMemo(() => [...new Set((data ?? []).map((c) => c.role))].sort(), [data])
  const rows = useMemo(
    () =>
      (data ?? []).filter((c) => (role === 'all' || c.role === role) && (only === 'all' || c.status === only)),
    [data, role, only],
  )
  const counts = useMemo(() => {
    const n: Record<Status, number> = { failing: 0, unstable: 0, passing: 0, never: 0 }
    for (const c of data ?? []) n[c.status]++
    return n
  }, [data])

  const table = useTable({
    features,
    columns,
    data: rows,
    initialState: { sorting: [{ id: 'status', desc: false }] },
  })

  if (isPending) return <p className="p-6 text-sm text-ink/60">Loading…</p>
  if (error) return <p className="p-6 text-sm text-seal">Could not load the cases: {error.message}</p>

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-3">
        <ToggleGroup type="single" value={role} onValueChange={(v) => v && setRole(v)} aria-label="Role">
          <ToggleGroupItem value="all">all roles</ToggleGroupItem>
          {roles.map((r) => (
            <ToggleGroupItem key={r} value={r}>
              {r}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
        <ToggleGroup type="single" value={only} onValueChange={(v) => setOnly((v as Only) || 'all')} aria-label="Status">
          <ToggleGroupItem value="failing">failed · {counts.failing}</ToggleGroupItem>
          <ToggleGroupItem value="unstable">unstable · {counts.unstable}</ToggleGroupItem>
        </ToggleGroup>
        <span className="ml-auto text-xs text-ink/50">
          {rows.length} of {data.length} cases · {counts.passing} passed · {counts.never} never ran
        </span>
      </div>
      <div className="rounded-md border border-ink/10 bg-white">
        <Table>
          <TableHeader>
            {table.getHeaderGroups().map((hg) => (
              <TableRow key={hg.id} className="hover:bg-transparent">
                {hg.headers.map((h) => {
                  const sorted = h.column.getIsSorted()
                  return (
                    <TableHead key={h.id}>
                      {h.column.getCanSort() ? (
                        <button
                          type="button"
                          className="inline-flex items-center gap-1 hover:text-ink"
                          onClick={h.column.getToggleSortingHandler()}
                        >
                          <table.FlexRender header={h} />
                          {sorted === 'asc' && <ArrowUp className="size-3" />}
                          {sorted === 'desc' && <ArrowDown className="size-3" />}
                        </button>
                      ) : (
                        <table.FlexRender header={h} />
                      )}
                    </TableHead>
                  )
                })}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getAllCells().map((cell) => (
                  <TableCell key={cell.id}>
                    <table.FlexRender cell={cell} />
                  </TableCell>
                ))}
              </TableRow>
            ))}
            {rows.length === 0 && (
              <TableRow>
                <TableCell colSpan={columns.length} className="py-6 text-center text-xs text-ink/50">
                  No case matches these filters.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
      <p className="text-xs text-ink/45">
        Status, pass^k and trials are those of each case's last recorded run. Cost is what Claude Code reports the
        run's sessions would cost at API prices, not what a subscription is charged.
      </p>
    </div>
  )
}
