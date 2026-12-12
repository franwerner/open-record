package governance

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
)

// ImpactTask is the task an `impact --files` query ranks its records
// against (task 28): the same --literal, --question and --context a search
// takes, and where the ranking is stored and who ran it.
type ImpactTask struct {
	Literal   []string
	Questions []string
	Context   string
	Main      string
	Session   string
}

// ImpactFilesRanked is `impact --files` given a task: the same output as
// ImpactFiles, plus the records it names ranked against the task by the
// search pipeline — embeddings and Jev over exactly those records — and
// stored as a search. The output gains "model", "served", "discarded" and
// "id", the stored search's id, which `review mark` takes; inside a Claude
// Code session only the served records are granted, as a search grants
// them. When the files name no record nothing is sent to either model and
// nothing is stored: "served" and "discarded" are empty and there is no id.
func ImpactFilesRanked(git Git, deps search.Deps, repo string, files, only []string, task ImpactTask) (Output, []finding.Finding, error) {
	output, rejected, err := ImpactFiles(git, repo, files, only)
	if err != nil || rejected != nil {
		return output, rejected, err
	}
	paths, err := recordPaths(output, "")
	if err != nil {
		return nil, nil, err
	}
	if len(paths) == 0 {
		output["served"] = []search.Record{}
		output["discarded"] = []string{}
		return output, nil, nil
	}
	ranked, err := search.RunScope(deps, search.ScopeRequest{
		Paths:     paths,
		Files:     files,
		Literal:   task.Literal,
		Questions: task.Questions,
		Context:   task.Context,
		Repo:      repo,
		Main:      task.Main,
		Session:   task.Session,
	})
	if err != nil {
		return nil, nil, err
	}
	output["model"] = ranked.Model
	output["served"] = ranked.Records
	output["discarded"] = ranked.Discarded
	output["id"] = ranked.ID
	return output, nil, nil
}
