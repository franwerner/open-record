package flows

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/franwerner/open-record/evals/harness"
)

// impact-review: `openrecord impact --files … --for-review --context …` as orlab, in a project of orlab's
// home holding a built fixture (options.project, relative to orlab's home). Its input is
// {files: [paths], context: text}. Relations: governs, related — the groups the command hands records over
// in. It needs the binary installed for orlab (evals/lab/refresh.sh).

type impactReview struct{}

// ImpactReviewArgv is the command: as orlab, in the project, `openrecord impact … --for-review`.
func ImpactReviewArgv(project string, files []string, context string) []string {
	parts := []string{"openrecord impact --files"}
	for _, f := range files {
		parts = append(parts, harness.Quote(f))
	}
	parts = append(parts, "--for-review --context", harness.Quote(context))
	return []string{"sudo", "-n", "-iu", "orlab", "bash", "-lc", "cd " + harness.Quote(project) + " && exec " + strings.Join(parts, " ")}
}

func (impactReview) Run(c *harness.Case, _ *harness.Benchmark, options *harness.OMap[any], _ harness.Open) (harness.Answer, error) {
	project, ok := options.Get("project")
	if _, isString := project.(string); !ok || !isString {
		return harness.Answer{}, errors.New("impact-review: options.project names the project in orlab's home")
	}
	raw, _ := c.Input.Get("files")
	var files []string
	if xs, isList := raw.([]any); isList {
		for _, x := range xs {
			files = append(files, harness.JSString(x))
		}
	} else {
		files = []string{harness.FieldString(c.Input, "files")}
	}
	output, err := runImpact(ImpactReviewArgv(project.(string), files, harness.FieldString(c.Input, "context")))
	if err != nil {
		return harness.Answer{}, err
	}
	records := harness.NewOMap[harness.Relation]()
	list, _ := output["records"].([]any)
	for _, x := range list {
		r, _ := x.(map[string]any)
		rel := harness.Relation{Relation: harness.JSString(r["group"])}
		if _, ok := r["group"]; !ok {
			rel.Relation = harness.Undefined
		}
		if note, ok := r["note"]; ok {
			why := harness.JSString(note)
			rel.Why = &why
		}
		records.Set(harness.JSString(r["path"]), rel)
	}
	meta := harness.NewOMap[float64]()
	discarded, _ := output["discarded"].(float64)
	meta.Set("discarded", discarded)
	return harness.Answer{Records: records, Meta: meta}, nil
}

func (impactReview) Rescore(string) (harness.Rescore, bool) { return nil, false }

// runImpact returns the command's JSON output, parsed.
func runImpact(argv []string) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: openrecord as orlab, the command ImpactReviewArgv builds
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		why := stdout.String()
		if why == "" {
			why = stderr.String()
		}
		if why == "" {
			why = err.Error()
		}
		return nil, errors.New("impact --for-review failed: " + harness.Head(why, 500))
	}
	var out map[string]any
	if json.Unmarshal(stdout.Bytes(), &out) != nil {
		return nil, errors.New("impact --for-review printed no JSON: " + harness.Head(stdout.String(), 300))
	}
	return out, nil
}
