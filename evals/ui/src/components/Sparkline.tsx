import { Line, LineChart, ResponsiveContainer, YAxis } from 'recharts'
import type { TrendPoint } from '@/lib/api'

// A case's trend: the share of its trials that passed, one point per recorded run, oldest first.
export function Sparkline({ points }: { points: TrendPoint[] }) {
  if (points.length === 0) return <span className="text-xs text-ink/30">—</span>
  const data = points.map((p) => ({ rate: p.rate }))
  return (
    <div className="h-6 w-24" title={points.map((p) => `${p.date.slice(0, 10)}: ${pct(p.rate)}`).join('\n')}>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={data} margin={{ top: 3, right: 3, bottom: 3, left: 3 }}>
          <YAxis hide domain={[0, 1]} />
          <Line
            type="linear"
            dataKey="rate"
            stroke="var(--color-ink)"
            strokeWidth={1.5}
            dot={data.length === 1 ? { r: 2, fill: 'var(--color-ink)' } : false}
            isAnimationActive={false}
          />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

const pct = (r: number | null) => (r === null ? 'n/a' : `${Math.round(r * 100)}%`)
