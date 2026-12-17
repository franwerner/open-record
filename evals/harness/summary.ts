// What a benchmark's report.ts returns from a run's results, and what the history keeps and compares.

// A cell of the summary table: a count, or a count of how many.
export interface Cell {
  got: number;
  of?: number;
}

export interface Summary {
  // headline is one line for the history's README.
  headline: string;
  // table is the run's table, in Markdown.
  table: string;
  // rows are the numbers two runs are compared on, cell by cell.
  rows: { label: string; cells: Record<string, Cell> }[];
  errors: number;
  stats?: Record<string, Record<string, number>>;
  perTest: unknown[];
}


export const cell = (c: Cell) => (c.of === undefined ? `${c.got}` : `${c.got} of ${c.of}`);
