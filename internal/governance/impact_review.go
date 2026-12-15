package governance

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
	"github.com/franwerner/open-record/internal/store"
)

// ReviewTask is the task `impact --for-review` has its records reviewed
// against, and where the review is stored and who asked for it.
type ReviewTask struct {
	Context   string
	Questions []string
	Main      string
	Session   string
}

// ReviewOutput is what `impact --for-review` prints: each file's components,
// the records the reviewer handed over, each with its group and note, how many
// it left out, its model, and the id the review is stored under.
type ReviewOutput struct {
	Files     map[string][]string `json:"files"`
	Records   []ReviewedRecord    `json:"records"`
	Discarded int                 `json:"discarded"`
	Model     string              `json:"model,omitempty"`
	ID        string              `json:"id,omitempty"`
}

// ImpactFilesForReview is `impact --files --for-review`: every record
// `impact --files` names for the files — every decision of every component
// containing one, root included, and the specs naming them — reviewed against
// the task by a session of its own, with no count limit. The review is stored
// complete, every record it hands over with its verdict and note, and granted
// to the session that asked. When the files name no record, nothing is asked
// and nothing is stored.
func ImpactFilesForReview(git Git, reviewer Reviewer, clock search.Clock, repo string, files []string, task ReviewTask) (ReviewOutput, []finding.Finding, error) {
	findings, err := check.Store(repo, store.Coordinate{}, git)
	if err != nil {
		return ReviewOutput{}, nil, err
	}
	if finding.HasError(findings) {
		return ReviewOutput{}, findings, nil
	}
	owners, decisions, specs, err := FilesGovernance(git, repo, files)
	if err != nil {
		return ReviewOutput{}, nil, err
	}
	out := ReviewOutput{Files: owners, Records: []ReviewedRecord{}}

	seen := map[string]bool{}
	var paths []string
	for _, refs := range decisions {
		for _, ref := range refs {
			if !seen[ref.Path] {
				seen[ref.Path] = true
				paths = append(paths, ref.Path)
			}
		}
	}
	for _, ref := range specs {
		if !seen[ref.Path] {
			seen[ref.Path] = true
			paths = append(paths, ref.Path)
		}
	}
	if len(paths) == 0 {
		return out, nil, nil
	}
	sort.Strings(paths)

	scope := make([]scopeRecord, 0, len(paths))
	for _, path := range paths {
		kind := store.Decisions
		if strings.HasPrefix(path, string(store.Specs)+"/") {
			kind = store.Specs
		}
		record, _ := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(path)), kind)
		scope = append(scope, scopeRecord{Path: path, Title: record.Title, Description: record.Description, Body: record.Body})
	}

	kept, dropped, err := reviewRecords(reviewer, ReviewedChange{Context: task.Context, Questions: task.Questions, Files: files}, scope)
	if err != nil {
		return ReviewOutput{}, nil, err
	}

	served := make([]search.Entry, 0, len(kept))
	for _, record := range kept {
		verdict := search.VerdictGoverns
		if record.Group == GroupRelated {
			verdict = search.VerdictRelated
		}
		served = append(served, search.Entry{Path: record.Path, Verdict: verdict, Reason: record.Note})
	}
	discarded := make([]search.Entry, 0, len(dropped))
	for _, path := range dropped {
		discarded = append(discarded, search.Entry{Path: path})
	}
	questions := task.Questions
	if questions == nil {
		questions = []string{}
	}
	now := clock.Now()
	stored := search.New(search.NewID(now), reviewer.Model(), search.Inputs{
		For: []string{}, Files: files, Literal: []string{}, Questions: questions, Context: task.Context,
	}, served, discarded, now)
	if store.ValidID(task.Session) {
		stored.Session = task.Session
	}
	if err := search.SaveReviewed(task.Main, stored, now); err != nil {
		return ReviewOutput{}, nil, err
	}

	out.Records = append(out.Records, kept...)
	out.Discarded = len(dropped)
	out.Model = reviewer.Model()
	out.ID = stored.ID
	return out, nil, nil
}
