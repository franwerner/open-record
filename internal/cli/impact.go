package cli

import (
	"errors"
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/governance"
	"github.com/franwerner/open-record/internal/infra/clock"
	"github.com/franwerner/open-record/internal/infra/git"
	"github.com/franwerner/open-record/internal/search"
)

type impactOptions struct {
	only      *string
	literal   *verbatim
	questions *verbatim
	context   *string
	forReview *bool
}

// impactFlags registers `--only`. `--files` is deliberately not registered
// here as a live flag — extractFiles (below) strips every `--files`
// occurrence out of the argument list before flag.Parse ever runs, because
// the standard library's flag.Var accepts exactly one value per
// occurrence, never a run of several. A placeholder is registered anyway,
// purely so `--help` still lists it; flag.Parse never actually sees a
// `--files` token to assign it.
func impactFlags(flags *flag.FlagSet) *impactOptions {
	options := &impactOptions{literal: &verbatim{}, questions: &verbatim{}}
	flags.Var(&repeated{}, "files", "one or more code files this task will touch — `--files a b c`, repeated, or comma-separated — mutually exclusive with a record path")
	options.only = flags.String("only", "", "comma-separated section names to keep; the identity key always stays")
	options.context = flags.String("context", "", "with --files: the task, in one line — with --question, Jev scores the records found against it; with --for-review, the reviewer judges them")
	flags.Var(options.questions, "question", "with --files: a question to the embedded store, compared with the records found — repeatable, 1 to 10; needs --context")
	options.forReview = flags.Bool("for-review", false, "with --files and --context: have a Claude Code session of its own review every record found against the task, and hand over those that govern it or relate to it, each with a note")
	flags.Var(options.literal, "literal", "with --files and a task: a literal term to match verbatim in the records found — repeatable, at most 10")
	return options
}

// extractFiles pulls `--files` (and `-files`, bare or `=value`) out of args
// before flag.Parse ever sees it. Its approved syntax, `--files
// <file...>`, takes every following non-flag token as its own file — not
// just the first, which is all the standard flag package would give a
// `--files a b` invocation on its own, silently stranding "b" as a
// trailing positional flag.Parse stops at and never reports. Repeating the
// flag (`--files a --files b`) still works, and so does comma-separating
// one token (`--files a,b`) — each captured token is split the same way
// `repeated.Set` already splits every other comma-separated flag in this
// CLI, so the three spellings are interchangeable and may be mixed freely.
func extractFiles(args []string) (files []string, rest []string) {
	isFilesFlag := func(arg string) bool { return arg == "--files" || arg == "-files" }
	addToken := func(token string) {
		for _, part := range strings.Split(token, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				files = append(files, trimmed)
			}
		}
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case isFilesFlag(arg):
			index++
			for index < len(args) && !strings.HasPrefix(args[index], "-") {
				addToken(args[index])
				index++
			}
			index-- // the outer loop's own increment accounts for this step
		case strings.HasPrefix(arg, "--files="):
			addToken(strings.TrimPrefix(arg, "--files="))
		case strings.HasPrefix(arg, "-files="):
			addToken(strings.TrimPrefix(arg, "-files="))
		default:
			rest = append(rest, arg)
		}
	}
	return files, rest
}

func runImpact(env Env, args []string) error {
	subject, rest := splitPositional(args)
	filesFromFlag, remaining := extractFiles(rest)

	flags := flagSet("impact")
	options := impactFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	// Every `--files` token was already removed above, so anything
	// flag.Parse still has left over is a stray positional — never silently
	// dropped, never guessed to be a file it was never attached to.
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "impact: unexpected argument(s): %s", strings.Join(leftover, " "))
	}

	files := filesFromFlag
	only := splitOnly(*options.only)

	if len(subject) > 0 && len(files) > 0 {
		return Errorf(finding.CodeUsage, "impact takes a record path or --files, never both")
	}
	if len(subject) == 0 && len(files) == 0 {
		return Errorf(finding.CodeUsage, "impact needs a record path or one or more --files")
	}

	if *options.forReview {
		return runForReview(env, files, only, options)
	}

	// Ranked is decided by which flags were given, never by their values: an
	// empty --context "$TASK" is a usage error, not a silent unranked query.
	ranked := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "context" || f.Name == "question" || f.Name == "literal" {
			ranked = true
		}
	})
	if ranked && len(files) == 0 {
		return Errorf(finding.CodeUsage, "impact takes --context, --question and --literal only with --files")
	}
	var task governance.ImpactTask
	if ranked {
		var err error
		if task, err = impactTask(options); err != nil {
			return err
		}
	}

	if len(files) > 0 {
		if err := governance.ValidateOnly("files", only); err != nil {
			return err
		}
		if ranked {
			return runImpactFilesRanked(env, files, only, task)
		}
		return runImpactFiles(env, files, only)
	}

	if err := governance.ValidateOnly("record", only); err != nil {
		return err
	}
	target, err := oneArgument("impact", subject, "a record path")
	if err != nil {
		return err
	}
	return runImpactRecord(env, target, only)
}

// impactTask reads the task flags of a ranked query: --context is required
// and non-blank, --question is required with 1 to 10 non-blank values (a
// blank one is dropped, so `--question ""` alone is missing, never an
// unranked query), and --literal takes at most 10 terms, as in search.
func impactTask(options *impactOptions) (governance.ImpactTask, error) {
	contextText := strings.TrimSpace(*options.context)
	questions := []string(*options.questions)
	literal := []string(*options.literal)
	if contextText == "" {
		return governance.ImpactTask{}, Errorf(finding.CodeUsage, "impact needs --context to rank its records")
	}
	if len(questions) == 0 {
		return governance.ImpactTask{}, Errorf(finding.CodeUsage, "impact needs --question to rank its records")
	}
	if len(questions) > search.MaxQuestions {
		return governance.ImpactTask{}, Errorf(finding.CodeUsage, "impact allows at most %d --question values, got %d", search.MaxQuestions, len(questions))
	}
	if len(literal) > search.MaxLiteralTerms {
		return governance.ImpactTask{}, Errorf(finding.CodeUsage, "impact allows at most %d --literal terms, got %d", search.MaxLiteralTerms, len(literal))
	}
	return governance.ImpactTask{Literal: literal, Questions: questions, Context: contextText}, nil
}

// runForReview checks the flags of `impact --files --for-review` and runs it:
// --context is required and non-blank, --question optional with at most 10
// values, and --literal and --only are refused, since the output is the same
// compact list whatever is asked.
func runForReview(env Env, files, only []string, options *impactOptions) error {
	if len(files) == 0 {
		return Errorf(finding.CodeUsage, "impact takes --for-review only with --files")
	}
	if len(only) > 0 {
		return Errorf(finding.CodeUsage, "impact --for-review takes no --only: its output is always the same list")
	}
	if len(*options.literal) > 0 {
		return Errorf(finding.CodeUsage, "impact --for-review takes no --literal")
	}
	contextText := strings.TrimSpace(*options.context)
	if contextText == "" {
		return Errorf(finding.CodeUsage, "impact --for-review needs --context: the task the records are reviewed against")
	}
	questions := []string(*options.questions)
	if len(questions) > search.MaxQuestions {
		return Errorf(finding.CodeUsage, "impact allows at most %d --question values, got %d", search.MaxQuestions, len(questions))
	}
	return runImpactFilesForReview(env, files, governance.ReviewTask{Context: contextText, Questions: questions})
}

// splitOnly splits --only's comma-separated value into its section names,
// trimmed, dropping anything empty — the same shape `repeated` already
// gives a repeatable flag, inlined here since `--only` is given once.
func splitOnly(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var result []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func runImpactRecord(env Env, target string, only []string) error {
	output, rejected, err := governance.ImpactRecord(git.Runner{}, env.Repo, target, only)
	if err != nil {
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"record":   target,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	return env.WriteJSON(output)
}

func runImpactFiles(env Env, files []string, only []string) error {
	output, rejected, err := governance.ImpactFiles(git.Runner{}, env.Repo, files, only)
	if err != nil {
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"files":    files,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	return env.WriteJSON(output)
}

// runImpactFilesRanked is files mode with a task: the clients are built
// before anything runs, so a missing key sends nothing, and the ranking is
// stored as a search (governance.ImpactFilesRanked): it grants nothing until
// `review mark` marks a served record governs or contradicts. Unranked
// impact grants nothing at all: it only lists (task 28 S17).
func runImpactFilesRanked(env Env, files, only []string, task governance.ImpactTask) error {
	deps, err := searchClients(env)
	if err != nil {
		return err
	}
	task.Main = env.Main
	task.Session = sessionEnv()
	output, rejected, err := governance.ImpactFilesRanked(git.Runner{}, deps, env.Repo, files, only, task)
	if err != nil {
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"files":    files,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	return env.WriteJSON(output)
}

// runImpactFilesForReview has every record of the files' components reviewed
// by a Claude Code session of its own and hands over the result, already
// stored and granted to the session that ran it
// (governance.ImpactFilesForReview).
func runImpactFilesForReview(env Env, files []string, task governance.ReviewTask) error {
	task.Main = env.Main
	task.Session = sessionEnv()
	output, rejected, err := governance.ImpactFilesForReview(git.Runner{}, claudeReviewer{}, clock.System{}, env.Repo, files, task)
	if err != nil {
		var item finding.Finding
		if errors.As(err, &item) && item.Code == finding.CodeReviewerUnavailable {
			item.Message += ". If the call was chained with another command: " + sandboxAdvice
			return item
		}
		return err
	}
	if rejected != nil {
		if err := env.WriteJSON(map[string]any{
			"files":    files,
			"findings": rejected,
		}); err != nil {
			return err
		}
		return errExitWithReport
	}
	return env.WriteJSON(output)
}
