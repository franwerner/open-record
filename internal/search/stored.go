// The stored search and its review lifecycle (`review mark|status`): a
// search is stored once it is made, then served records are given a verdict,
// until every one of them has one and the search is complete.
//
// A stored search lives under .openrecord/.searches, one JSON file per id,
// written through a temporary file and renamed so an interrupted write never
// leaves a half-written search behind. The directory is created with its own
// .gitignore, so nothing here ever needs to touch a project's own one.

package search

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/franwerner/open-record/internal/store"
)

// Verdicts. contradicts implies governs — a record that contradicts the
// context is, by definition, one that governs it.
const (
	VerdictGoverns     = "governs"
	VerdictContradicts = "contradicts"
	VerdictUnrelated   = "unrelated"
	// VerdictRelated is only ever given by the reviewer of `impact
	// --for-review`: the record is worth reading for the change, and nothing
	// in its code is decided by it. `review mark` does not take it.
	VerdictRelated = "related"
)

func validVerdict(v string) bool {
	switch v {
	case VerdictGoverns, VerdictContradicts, VerdictUnrelated:
		return true
	default:
		return false
	}
}

// Errors Mark returns. A caller maps these to a coded failure with
// errors.Is — they are never shown to a person as-is.
var (
	// ErrSearchNotFound means the id names no stored search.
	ErrSearchNotFound = errors.New("search not found")
	// ErrRecordNotInSearch means the path is neither served nor discarded in
	// this search.
	ErrRecordNotInSearch = errors.New("record is neither served nor discarded in this search")
	// ErrInvalidVerdict means the verdict is outside the three the lifecycle
	// knows.
	ErrInvalidVerdict = errors.New("invalid verdict")
	// ErrMissingReason means a mark came without a reason, or with a blank
	// one (task 28 S18).
	ErrMissingReason = errors.New("a verdict needs a reason")
	// ErrReasonNotOneLine means a mark's reason spans more than one line.
	ErrReasonNotOneLine = errors.New("a reason is one line")
)

// LineBreaks are the characters that end a line — the ASCII ones and
// Unicode's next-line, line and paragraph separators. A reason holds none.
const LineBreaks = "\r\n\v\f\u0085\u2028\u2029"

// checkReason is task 28 S18's rule: every verdict carries a one-line reason.
// It returns the reason trimmed, the form that is stored. Only presence and
// shape are checked — never whether the reason is right.
func checkReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return "", ErrMissingReason
	}
	if strings.ContainsAny(trimmed, LineBreaks) {
		return "", fmt.Errorf("%w: %q", ErrReasonNotOneLine, trimmed)
	}
	return trimmed, nil
}

// searchesDirName is the directory every stored search lives under, inside
// the store root.
const searchesDirName = ".searches"

// Version is the one stored-search shape this build knows how to read and
// write.
const Version = 1

// Literal is the local, exact half of a record's hit — never sent to Jev,
// only recorded alongside the score so a reviewer sees why a record matched.
type Literal struct {
	Terms []string `json:"terms"`
	Line  int      `json:"line"`
	Text  string   `json:"text"`
	Hits  int      `json:"hits"`
}

// Semantic is the meaning pass's half of a record's hit: the line its best
// chunk starts at, and that chunk's first line.
type Semantic struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Part is a record's best part for the --question values: the chunk Chunks
// cuts whose vector is closest to whichever question it matches best, whole, and the file line it
// starts at. Every served record carries one, whatever served it.
type Part struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Entry is one record inside a stored search. A served entry carries what
// search served for it — its hits and its part; a discarded entry is its path
// only. Either one gets a verdict once marked. A search stored by an older
// build may carry a record's content and when it was opened: Load ignores
// both, and the next Save drops them.
type Entry struct {
	Path     string    `json:"path"`
	Literal  *Literal  `json:"literal,omitempty"`
	Semantic *Semantic `json:"semantic,omitempty"`
	Part     *Part     `json:"part,omitempty"`
	Verdict  string    `json:"verdict,omitempty"`
	Reason   string    `json:"reason,omitempty"`
}

// Inputs is exactly what the caller gave `search`, kept so a stored search is
// self-describing. Files is set only on a search `impact --files` ran over
// its own records (task 28): the code files that chose its scope. Questions
// are the --question values; a search stored before --question replaced
// --semantic carries one "semantic" string instead, which UnmarshalJSON reads
// as the one question it was. Writing always uses "questions".
type Inputs struct {
	For       []string `json:"for"`
	Files     []string `json:"files,omitempty"`
	Literal   []string `json:"literal"`
	Questions []string `json:"questions"`
	Context   string   `json:"context"`
	Omit      []string `json:"omit,omitempty"`
}

// UnmarshalJSON reads Inputs, and an older search's "semantic" string as a
// one-element Questions when "questions" is absent, so `review mark|status`
// keep working on searches stored before the rename.
func (i *Inputs) UnmarshalJSON(raw []byte) error {
	type plain Inputs
	var decoded struct {
		plain
		Semantic *string `json:"semantic"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	*i = Inputs(decoded.plain)
	if i.Questions == nil && decoded.Semantic != nil && *decoded.Semantic != "" {
		i.Questions = []string{*decoded.Semantic}
	}
	if i.Questions == nil {
		i.Questions = []string{}
	}
	return nil
}

// Search is one stored search: its inputs, what it served and discarded, and
// the verdicts layered onto its entries.
type Search struct {
	Version     int        `json:"version"`
	ID          string     `json:"id"`
	Model       string     `json:"model"`
	Inputs      Inputs     `json:"inputs"`
	Served      []Entry    `json:"served"`
	Discarded   []Entry    `json:"discarded"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at"`
	// Session is the Claude Code session that ran the search, when one did:
	// the served records review marks governs or contradicts are granted to
	// that session (task 28, grantReviewed).
	Session string `json:"session,omitempty"`
}

// New builds a search with its creation-time invariants already applied:
// UpdatedAt starts equal to CreatedAt, and a search that serves nothing is
// complete from the moment it exists — there is nothing left to review.
func New(id, model string, inputs Inputs, served, discarded []Entry, now time.Time) *Search {
	s := &Search{
		Version:   Version,
		ID:        id,
		Model:     model,
		Inputs:    inputs,
		Served:    served,
		Discarded: discarded,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if len(served) == 0 {
		completed := now
		s.CompletedAt = &completed
	}
	return s
}

// NewID names a search: store.StampID, a sortable UTC timestamp plus 6
// random hex characters.
func NewID(now time.Time) string {
	return store.StampID(now)
}

func searchesDir(repo string) string {
	return filepath.Join(repo, store.Root, searchesDirName)
}

// Save writes a search through store.WriteAtomic, so an interrupted write
// leaves no half-written search behind and two saves never collide. The
// directory is created, with its own .gitignore, the first time anything is
// saved.
func Save(repo string, s *Search) error {
	dir := searchesDir(repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := ensureGitignore(dir); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return store.WriteAtomic(filepath.Join(dir, s.ID+".json"), append(raw, '\n'))
}

// ensureGitignore writes the directory's own .gitignore the first time it is
// needed. It never touches a project's own .gitignore — this is the one
// thing that lets every user's store stay untouched by this feature.
func ensureGitignore(dir string) error {
	path := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte("*\n"), 0o644)
}

// Load reads a stored search by id. An unknown or malformed id, or one that
// would escape the searches directory, is reported identically as
// ErrSearchNotFound — there is nothing more specific a caller could act on.
func Load(repo, id string) (*Search, error) {
	safeID, err := sanitizeID(id)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(searchesDir(repo), safeID+".json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrSearchNotFound, id)
		}
		return nil, err
	}
	var s Search
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrSearchNotFound, id)
	}
	return &s, nil
}

// lockSearch takes the lock of the search stored under id: a <id>.lock file
// next to it, which `.searches/`' own .gitignore keeps out of git. An unknown
// id is ErrSearchNotFound, and no lock file is created for it.
func lockSearch(repo, id string) (func() error, error) {
	safeID, err := sanitizeID(id)
	if err != nil {
		return nil, err
	}
	dir := searchesDir(repo)
	if _, err := os.Stat(filepath.Join(dir, safeID+".json")); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrSearchNotFound, id)
		}
		return nil, err
	}
	return store.Lock(filepath.Join(dir, safeID+".lock"))
}

// sanitizeID refuses anything that could climb out of the searches
// directory. An id is never a path — it is a value this package minted
// itself — so anything shaped like one is wrong rather than merely unusual.
func sanitizeID(id string) (string, error) {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return "", fmt.Errorf("%w: %q", ErrSearchNotFound, id)
	}
	return id, nil
}

func (s *Search) findServed(path string) *Entry {
	for index := range s.Served {
		if s.Served[index].Path == path {
			return &s.Served[index]
		}
	}
	return nil
}

func (s *Search) findDiscarded(path string) *Entry {
	for index := range s.Discarded {
		if s.Discarded[index].Path == path {
			return &s.Discarded[index]
		}
	}
	return nil
}

// Mark stores a verdict and its one-line reason (checkReason) for a served
// or a discarded record, and advances UpdatedAt. Marking again replaces the
// earlier verdict and reason; a refused mark changes nothing. Only a served record's verdict can complete the search: the mark
// that gives the last served record its verdict sets CompletedAt, and
// nothing clears it afterward. Marking a discarded record never affects
// completion.
func (s *Search) Mark(path, verdict, reason string, now time.Time) error {
	if !validVerdict(verdict) {
		return fmt.Errorf("%w: %q", ErrInvalidVerdict, verdict)
	}
	reason, err := checkReason(reason)
	if err != nil {
		return err
	}
	servedEntry := s.findServed(path)
	entry := servedEntry
	if entry == nil {
		entry = s.findDiscarded(path)
	}
	if entry == nil {
		return fmt.Errorf("%w: %s", ErrRecordNotInSearch, path)
	}
	entry.Verdict = verdict
	entry.Reason = reason
	s.UpdatedAt = now

	if servedEntry != nil {
		s.maybeComplete(now)
	}
	return nil
}

// maybeComplete sets CompletedAt the first time every served record has a
// verdict. Once set, nothing in this package clears it — a later remark of a
// served record changes its verdict, never the search's completion.
func (s *Search) maybeComplete(now time.Time) {
	if s.CompletedAt != nil {
		return
	}
	for _, entry := range s.Served {
		if entry.Verdict == "" {
			return
		}
	}
	completed := now
	s.CompletedAt = &completed
}
