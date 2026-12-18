import { Cases } from '@/screens/Cases'

export function App() {
  return (
    <div className="mx-auto max-w-6xl px-5 py-5">
      <header className="mb-4 flex items-baseline gap-3">
        <h1 className="font-mono text-lg font-semibold tracking-tight lowercase">
          openrecord<span className="text-seal">.</span> evals
        </h1>
        <span className="text-xs text-ink/50">Cases</span>
      </header>
      <Cases />
    </div>
  )
}
