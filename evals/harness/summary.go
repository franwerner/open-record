package harness

import "strconv"

// What a report returns from a run's results, and what the history keeps and compares.

// Cell is a cell of the summary table: a count, or a count of how many.
type Cell struct {
	Got int  `json:"got"`
	Of  *int `json:"of,omitempty"`
}

// Of is a cell of a count of how many.
func Of(got, of int) Cell { return Cell{Got: got, Of: &of} }

// Got is a cell of a plain count.
func Got(got int) Cell { return Cell{Got: got} }

// String is the cell as the tables show it: "3" or "3 of 4".
func (c Cell) String() string {
	if c.Of == nil {
		return strconv.Itoa(c.Got)
	}
	return strconv.Itoa(c.Got) + " of " + strconv.Itoa(*c.Of)
}

// Row is a row of the summary: the numbers two runs are compared on, cell by cell.
type Row struct {
	Label string      `json:"label"`
	Cells *OMap[Cell] `json:"cells"`
}

// Summary is a run's report.
type Summary struct {
	// Headline is one line for the history's README.
	Headline string `json:"headline"`
	// Table is the run's table, in Markdown.
	Table  string                `json:"table"`
	Rows   []Row                 `json:"rows"`
	Errors int                   `json:"errors"`
	Stats  *OMap[*OMap[float64]] `json:"stats,omitempty"`
	// PerTest is one compact line per answer, kept in the history as per_test.
	PerTest []any `json:"-"`
}
