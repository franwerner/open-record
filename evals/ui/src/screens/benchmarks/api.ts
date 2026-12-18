// GET /api/benchmarks (evals/harness/server/benchmarks.go): the runs of the tools of evals/tools/.

export type BenchmarkRun = {
  fixture: string
  flow: string
  // The record's date, RFC 3339 as the tool wrote it.
  date: string
  // The command as recorded (the tool and its flags), and the tool alone.
  tool: string
  base: string
  version: string
  // The query set's fingerprint.
  queries: string
  rule: string
  // The run's row in its folder's README.md; "" when there is none.
  headline: string
  // The run's JSON, relative to evals/fixtures/.
  report: string
}

export async function fetchBenchmarks(): Promise<BenchmarkRun[]> {
  const res = await fetch('/api/benchmarks')
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(body.error ?? res.statusText)
  }
  return ((await res.json()) as { runs: BenchmarkRun[] }).runs
}
