package main

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/franwerner/open-record/internal/check"
)

// chunk is one piece of a record that gets its own vector: the record it
// belongs to, the 1-based line of the file it starts at, and the exact text
// sent to the embedding model.
type chunk struct {
	Record string
	Line   int
	Text   string
}

// variant is one way of cutting a store into chunks, and of writing the query
// that is compared against them.
type variant struct {
	Name   string
	About  string
	Chunks func(record) []chunk
	Query  func(string) string
}

// variants are the chunkings the bench compares. "whole" and "qmd" reproduce
// what qmd does today, its title/query prefixes included; "parts" and
// "parts+context" cut a record by its own structure and send plain text.
var variants = []variant{
	{
		Name:   "whole",
		About:  "the whole file as one chunk, as qmd embeds any file up to 3600 characters",
		Chunks: wholeChunks,
		Query:  qmdQuery,
	},
	{
		Name:   "qmd",
		About:  "qmd's generic markdown chunker, ported: 3600-character windows, 15% overlap, cuts scored by heading level",
		Chunks: qmdChunks,
		Query:  qmdQuery,
	},
	{
		Name:   "parts",
		About:  "the record's own structure: title and description, then one chunk per section and per scenario",
		Chunks: func(r record) []chunk { return partChunks(r, false) },
		Query:  plainQuery,
	},
	{
		Name:   "parts+context",
		About:  "as parts, each chunk prefixed with the record's kind, title and section",
		Chunks: func(r record) []chunk { return partChunks(r, true) },
		Query:  plainQuery,
	},
}

func plainQuery(query string) string { return query }

// qmdQuery is qmd's formatQueryForEmbedding for every model but Qwen3.
func qmdQuery(query string) string { return "task: search result | query: " + query }

// qmdDocument is qmd's formatDocForEmbedding for every model but Qwen3. The
// title is the record's own, which is generous to qmd: it reads a title from
// a heading or the file name, and a record has neither.
func qmdDocument(title, text string) string { return "title: " + title + " | text: " + text }

func wholeChunks(r record) []chunk {
	return []chunk{{Record: r.Path, Line: 1, Text: qmdDocument(r.Title, r.Raw)}}
}

func qmdChunks(r record) []chunk {
	var chunks []chunk
	for _, piece := range qmdChunkDocument(r.Raw) {
		line := strings.Count(r.Raw[:piece.Pos], "\n") + 1
		chunks = append(chunks, chunk{Record: r.Path, Line: line, Text: qmdDocument(r.Title, piece.Text)})
	}
	return chunks
}

// partChunks is the structure-aware chunking: the header (title and
// description) is one chunk, and every part check.Parts finds is another.
// With context, each chunk opens with a line naming the record's kind, its
// title and the part, so a section read alone still says whose it is.
func partChunks(r record, context bool) []chunk {
	header := r.Title + "\n" + r.Description
	label := kindLabel(r.Kind)
	if context {
		header = fmt.Sprintf("%s · %q\n%s", label, r.Title, header)
	}
	chunks := []chunk{{Record: r.Path, Line: 1, Text: header}}
	for _, part := range check.Parts(r.Body) {
		text := part.Text
		if context {
			where := part.Section
			if part.Scenario != "" {
				where = "Scenario: " + part.Scenario
			}
			text = fmt.Sprintf("%s · %q · %s\n%s", label, r.Title, where, text)
		}
		chunks = append(chunks, chunk{Record: r.Path, Line: r.BodyLine + part.Line - 1, Text: text})
	}
	return chunks
}

func kindLabel(kind string) string {
	if kind == "decision" {
		return "Decision"
	}
	return "Spec " + kind
}

// The rest of this file ports qmd's regex chunker (src/store.ts:
// scanBreakPoints, findCodeFences, findBestCutoff,
// chunkDocumentWithBreakPoints) at its default sizes. qmd counts UTF-16 code
// units; this counts bytes and never cuts inside a UTF-8 sequence, which is
// the same for the ASCII text records are written in.
const (
	qmdChunkChars   = 900 * 4
	qmdOverlapChars = 900 * 15 / 100 * 4
	qmdWindowChars  = 200 * 4
	qmdDecay        = 0.7
)

type qmdPiece struct {
	Text string
	Pos  int
}

type breakPoint struct {
	pos   int
	score float64
}

// qmdBreakPoints scores every newline by what follows it, keeping the best
// score per position as qmd's patterns do: a heading by its level, a code
// fence, a horizontal rule, a blank line, a list item, any newline.
func qmdBreakPoints(text string) []breakPoint {
	var points []breakPoint
	for pos := 0; pos < len(text); pos++ {
		if text[pos] != '\n' {
			continue
		}
		rest := text[pos+1:]
		line := rest
		if end := strings.IndexByte(rest, '\n'); end >= 0 {
			line = rest[:end]
		}
		score := 1.0
		hashes := len(line) - len(strings.TrimLeft(line, "#"))
		switch {
		case hashes >= 1:
			score = []float64{100, 90, 80, 70, 60, 50}[min(hashes, 6)-1]
		case strings.HasPrefix(line, "```"):
			score = 80
		case isRule(line) && strings.Contains(rest, "\n"):
			score = 60
		case strings.HasPrefix(rest, "\n") && (pos == 0 || text[pos-1] != '\n'):
			score = 20
		case isListItem(line):
			score = 5
		}
		points = append(points, breakPoint{pos: pos, score: score})
	}
	return points
}

func isRule(line string) bool {
	trimmed := strings.TrimRight(line, " \t")
	return trimmed == "---" || trimmed == "***" || trimmed == "___"
}

func isListItem(line string) bool {
	if len(line) >= 2 && (line[0] == '-' || line[0] == '*') && (line[1] == ' ' || line[1] == '\t') {
		return true
	}
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	return digits > 0 && len(line) > digits+1 && line[digits] == '.' && (line[digits+1] == ' ' || line[digits+1] == '\t')
}

// qmdFences are the [start, end) spans between "\n```" markers; an unclosed
// fence runs to the end.
func qmdFences(text string) [][2]int {
	var fences [][2]int
	open := -1
	for pos := 0; pos+4 <= len(text); pos++ {
		if !strings.HasPrefix(text[pos:], "\n```") {
			continue
		}
		if open < 0 {
			open = pos
			continue
		}
		fences = append(fences, [2]int{open, pos + 4})
		open = -1
	}
	if open >= 0 {
		fences = append(fences, [2]int{open, len(text)})
	}
	return fences
}

func insideFence(pos int, fences [][2]int) bool {
	for _, fence := range fences {
		if pos > fence[0] && pos < fence[1] {
			return true
		}
	}
	return false
}

func qmdBestCutoff(points []breakPoint, target int, fences [][2]int) int {
	best, bestScore := target, -1.0
	for _, point := range points {
		if point.pos < target-qmdWindowChars {
			continue
		}
		if point.pos > target {
			break
		}
		if insideFence(point.pos, fences) {
			continue
		}
		distance := float64(target-point.pos) / qmdWindowChars
		score := point.score * (1 - distance*distance*qmdDecay)
		if score > bestScore {
			best, bestScore = point.pos, score
		}
	}
	return best
}

func qmdChunkDocument(text string) []qmdPiece {
	if len(text) <= qmdChunkChars {
		return []qmdPiece{{Text: text, Pos: 0}}
	}
	points := qmdBreakPoints(text)
	fences := qmdFences(text)
	var pieces []qmdPiece
	pos := 0
	for pos < len(text) {
		target := min(pos+qmdChunkChars, len(text))
		end := target
		if end < len(text) {
			if cut := qmdBestCutoff(points, target, fences); cut > pos && cut <= target {
				end = cut
			}
		}
		if end <= pos {
			end = target
		}
		end = runeStart(text, end, pos)
		pieces = append(pieces, qmdPiece{Text: text[pos:end], Pos: pos})
		if end >= len(text) {
			break
		}
		last := pos
		pos = end - qmdOverlapChars
		if pos <= last {
			pos = end
		}
		pos = runeStart(text, pos, last)
	}
	return pieces
}

// runeStart moves a cut back to the start of the UTF-8 sequence it falls in,
// never before floor.
func runeStart(text string, pos, floor int) int {
	for pos > floor && pos < len(text) && !utf8.RuneStart(text[pos]) {
		pos--
	}
	return pos
}
