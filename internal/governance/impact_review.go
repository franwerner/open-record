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

// ReviewTask is the task `impact --for-review` filters its records against,
// and where the list is stored and who ran it.
type ReviewTask struct {
	Context   string
	Questions []string
	Main      string
	Session   string
}

// ReviewOutput is what `impact --for-review` prints: each file's components,
// the records handed to the review (path, title, description), how many the
// filter model discarded, the model, and the id `review mark` takes.
type ReviewOutput struct {
	Files     map[string][]string `json:"files"`
	Records   []FilterRecord      `json:"records"`
	Discarded int                 `json:"discarded"`
	Model     string              `json:"model,omitempty"`
	ID        string              `json:"id,omitempty"`
}

// ImpactFilesForReview is `impact --files --for-review`: every record
// `impact --files` names for the files — every decision of every component
// containing one, root included, and the specs naming them — minus the ones
// the filter model finds clearly unrelated to the task, with no count limit.
// The list is stored as a search, so the worker reviews it with `review mark`
// and the records it marks governs or contradicts are granted to its session.
// When the files name no record, nothing is asked and nothing is stored.
func ImpactFilesForReview(git Git, filter Filter, clock search.Clock, repo string, files []string, task ReviewTask) (ReviewOutput, []finding.Finding, error) {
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
	out := ReviewOutput{Files: owners, Records: []FilterRecord{}}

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

	scope := make([]FilterRecord, 0, len(paths))
	for _, path := range paths {
		kind := store.Decisions
		if strings.HasPrefix(path, string(store.Specs)+"/") {
			kind = store.Specs
		}
		record, _ := store.ReadRecord(filepath.Join(repo, store.Root, filepath.FromSlash(path)), kind)
		scope = append(scope, FilterRecord{Path: path, Title: record.Title, Description: record.Description})
	}

	kept, discarded, err := filterRecords(filter, FilterTask{Context: task.Context, Questions: task.Questions, Files: files}, scope)
	if err != nil {
		return ReviewOutput{}, nil, err
	}

	served := make([]search.Entry, 0, len(kept))
	for _, record := range kept {
		served = append(served, search.Entry{Path: record.Path})
	}
	dropped := make([]search.Entry, 0, len(discarded))
	for _, record := range discarded {
		dropped = append(dropped, search.Entry{Path: record.Path})
	}
	questions := task.Questions
	if questions == nil {
		questions = []string{}
	}
	now := clock.Now()
	stored := search.New(search.NewID(now), filter.Model(), search.Inputs{
		For: []string{}, Files: files, Literal: []string{}, Questions: questions, Context: task.Context,
	}, served, dropped, now)
	if store.ValidID(task.Session) {
		stored.Session = task.Session
	}
	if err := search.Save(task.Main, stored); err != nil {
		return ReviewOutput{}, nil, err
	}

	out.Records = append(out.Records, kept...)
	out.Discarded = len(discarded)
	out.Model = filter.Model()
	out.ID = stored.ID
	return out, nil, nil
}
