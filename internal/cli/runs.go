package cli

import (
	"errors"
	"flag"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/runs"
)

// The `run …` commands (except `run guard`) and `workspace prepare`: each
// parses its arguments, calls one use case of internal/runs, and writes its
// result. See docs/reference/cli-run.md.

// writeRunsResult writes a runs use case's outcome: value on success, a
// Refusal's report on stdout with the exit-with-report error, any other
// error as is.
func writeRunsResult(env Env, value any, err error) error {
	var refusal runs.Refusal
	if errors.As(err, &refusal) {
		if writeErr := env.WriteJSON(refusal.Report); writeErr != nil {
			return writeErr
		}
		return errExitWithReport
	}
	if err != nil {
		return err
	}
	return env.WriteJSON(value)
}

// refuseDuringTask wraps a command that writes a record or a check's
// configuration so it refuses, before doing anything at all, while a task
// is `in_progress` (runs.RefuseStoreWrite).
func refuseDuringTask(name string, command func(Env, []string) error) func(Env, []string) error {
	return func(env Env, args []string) error {
		if err := runs.RefuseStoreWrite(runsDeps(), env.Repo, name); err != nil {
			return err
		}
		return command(env, args)
	}
}

// extractScope pulls `--scope` (and `-scope`, bare or `=value`) out of args
// before flag.Parse ever sees it — the identical mechanism extractFiles
// (impact.go) already uses for `--files`, renamed here because `run
// start`'s own flag is `--scope`, never `--files`.
func extractScope(args []string) (scope []string, rest []string) {
	isScopeFlag := func(arg string) bool { return arg == "--scope" || arg == "-scope" }
	addToken := func(token string) {
		for _, part := range strings.Split(token, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				scope = append(scope, trimmed)
			}
		}
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case isScopeFlag(arg):
			index++
			for index < len(args) && !strings.HasPrefix(args[index], "-") {
				addToken(args[index])
				index++
			}
			index--
		case strings.HasPrefix(arg, "--scope="):
			addToken(strings.TrimPrefix(arg, "--scope="))
		case strings.HasPrefix(arg, "-scope="):
			addToken(strings.TrimPrefix(arg, "-scope="))
		default:
			rest = append(rest, arg)
		}
	}
	return scope, rest
}

// runStartOptions is `run start`'s parsed flags, `--scope` aside.
type runStartOptions struct {
	reason *string
	limit  *string
}

// runStartFlags registers `--scope` purely for `--help`'s benefit — the
// real parsing is extractScope's, the same split impactFlags' own
// `--files` placeholder already follows — and `--reason` and `--limit`
// for real.
func runStartFlags(flags *flag.FlagSet) runStartOptions {
	flags.Var(&repeated{}, "scope", "one or more store paths (groups or records), space-separated, repeated, or comma-separated; exclusive with --reason")
	return runStartOptions{
		reason: flags.String("reason", "", "why this run exists when no record stands behind the change (a typo, a dependency bump); exclusive with --scope"),
		limit:  flags.String("limit", strconv.Itoa(runs.DefaultRunLimit), "with neither --scope nor --reason: the most records to take from the roadmap's wave 0"),
	}
}

func runRunStart(env Env, args []string) error {
	subject, rest := splitPositional(args)
	scopeFromFlag, remaining := extractScope(rest)

	flags := flagSet("run start")
	options := runStartFlags(flags)
	if err := parseFlags(flags, remaining); err != nil {
		return err
	}
	if len(subject) > 0 {
		return Errorf(finding.CodeUsage, "run start takes no positional argument, got %s", strings.Join(subject, " "))
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run start: unexpected argument(s): %s", strings.Join(leftover, " "))
	}
	// At most one of the two (issue 19): --scope for records to implement,
	// --reason for a code change no record stands behind. With neither, the
	// run takes the roadmap's next wave (task 21), capped by --limit.
	reason := strings.TrimSpace(*options.reason)
	reasonGiven := flagWasSet(flags, "reason")
	fromRoadmap := len(scopeFromFlag) == 0 && !reasonGiven
	switch {
	case len(scopeFromFlag) > 0 && reasonGiven:
		return Errorf(finding.CodeUsage, "run start takes --scope or --reason, never both")
	case reasonGiven && reason == "":
		return Errorf(finding.CodeUsage, "run start: --reason is empty; give a reason, or use --scope with the records to implement")
	case flagWasSet(flags, "limit") && !fromRoadmap:
		return Errorf(finding.CodeUsage, "run start: --limit only caps a run taken from the roadmap, with neither --scope nor --reason")
	}
	// Parsed here rather than by flag.Int, so a bad value is reported as
	// --limit, the way the flag is documented and written.
	limit, limitErr := strconv.Atoi(strings.TrimSpace(*options.limit))
	if limitErr != nil || limit < 1 {
		return Errorf(finding.CodeUsage, "run start: --limit must be a positive number of records, got %q", *options.limit)
	}

	out, err := runs.Start(runsDeps(), runs.StartInput{
		Repo: env.Repo, Main: env.Main, Scope: scopeFromFlag, Reason: reason, ReasonGiven: reasonGiven,
		Limit: limit, SessionEnv: sessionEnv(),
	})
	return writeRunsResult(env, map[string]any{"run": out.Run, "plan": out.Plan}, err)
}

func runRunRoadmap(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run roadmap")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	if len(subject) > 0 || len(flags.Args()) > 0 {
		return Errorf(finding.CodeUsage, "run roadmap takes no arguments, got %s",
			strings.Join(append(subject, flags.Args()...), " "))
	}
	result, err := runs.Roadmap(runsDeps(), env.Repo, env.Main)
	return writeRunsResult(env, result, err)
}

type runTasksSetOptions struct {
	file  *string
	tasks *string
}

func runTasksSetFlags(flags *flag.FlagSet) *runTasksSetOptions {
	return &runTasksSetOptions{
		file: flags.String("file", "", "read the task list from this file instead of stdin"),
		// Inline, so a guarded session can set tasks in one plain
		// `openrecord` call: under `protect` a pipe (`echo ... | openrecord
		// run tasks set`) keeps the whole call in the sandbox, which cannot
		// write .openrecord/.
		tasks: flags.String("tasks", "", "the task list as a JSON array, inline, instead of --file or stdin"),
	}
}

func runRunTasksSet(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run tasks set")
	options := runTasksSetFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("run tasks set", subject, "a run id")
	if err != nil {
		return err
	}
	// Read only once the run is known to be open.
	read := func() ([]byte, error) {
		switch {
		case flagWasSet(flags, "tasks") && strings.TrimSpace(*options.file) != "":
			return nil, Errorf(finding.CodeUsage, "run tasks set takes --tasks or --file, never both")
		case flagWasSet(flags, "tasks"):
			return []byte(*options.tasks), nil
		default:
			return readTasksInput(*options.file)
		}
	}
	merged, err := runs.SetTasks(runsDeps(), runs.SetTasksInput{Main: env.Main, RunID: id, Read: read})
	return writeRunsResult(env, map[string]any{"run": id, "tasks": merged}, err)
}

// readTasksInput reads the raw task-list JSON from --file, or stdin when
// no file was given — the same split `hook check` already uses for its
// own stdin payload.
func readTasksInput(filePath string) ([]byte, error) {
	if strings.TrimSpace(filePath) != "" {
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return nil, Errorf(finding.CodeUsage, "--file %q: %v", filePath, err)
		}
		return raw, nil
	}
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, Errorf(finding.CodeUsage, "reading the task list from stdin: %v", err)
	}
	return raw, nil
}

func runRunTaskStart(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run task start")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	runID, taskID, err := twoArguments("run task start", subject, "a run id and a task id")
	if err != nil {
		return err
	}
	view, err := runs.StartTask(runsDeps(), runs.StartTaskInput{
		TaskInput:  runs.TaskInput{Repo: env.Repo, Main: env.Main, RunID: runID, TaskID: taskID},
		SessionEnv: sessionEnv(),
	})
	return writeRunsResult(env, map[string]any{"run": runID, "task": view}, err)
}

// runTaskDoneFlags registers `--audited` (task 22): the caller read the
// task's code and confirmed it satisfies the task's records, which the
// compliance event then lists as `audit`.
func runTaskDoneFlags(flags *flag.FlagSet) *bool {
	return flags.Bool("audited", false, "the task's code was read and confirmed to satisfy its records; its compliance events list audit")
}

func runRunTaskDone(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run task done")
	audited := runTaskDoneFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	runID, taskID, err := twoArguments("run task done", subject, "a run id and a task id")
	if err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run task done: unexpected argument(s): %s", strings.Join(leftover, " "))
	}
	out, err := runs.DoneTask(runsDeps(), runs.DoneTaskInput{
		TaskInput: runs.TaskInput{Repo: env.Repo, Main: env.Main, RunID: runID, TaskID: taskID},
		Audited:   *audited,
	})
	report := map[string]any{
		"run": runID, "task": out.Task,
		"checks": out.Checks, "sandboxes": out.Sandboxes,
	}
	if out.Warnings != nil {
		report["warnings"] = out.Warnings
	}
	return writeRunsResult(env, report, err)
}

type runGapAddOptions struct {
	id       *string
	question *string
	kind     *string
	record   *string
	evidence *repeated
	blocks   *repeated
}

func runGapAddFlags(flags *flag.FlagSet) *runGapAddOptions {
	options := &runGapAddOptions{evidence: &repeated{}, blocks: &repeated{}}
	options.id = flags.String("id", "", "the gap's own id — required")
	options.question = flags.String("question", "", "the question only a person can answer — required")
	options.kind = flags.String("kind", "", "missing, pending, or contradicts — required")
	options.record = flags.String("record", "", "the record this gap is about — required for pending/contradicts, forbidden for missing")
	flags.Var(options.evidence, "evidence", "one or more evidence refs: a record path, record#anchor, or file:line — required")
	flags.Var(options.blocks, "blocks", "one or more task ids this gap blocks, repeatable or comma-separated")
	return options
}

func runRunGapAdd(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run gap add")
	options := runGapAddFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	runID, err := oneArgument("run gap add", subject, "a run id")
	if err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run gap add: unexpected argument(s): %s", strings.Join(leftover, " "))
	}
	gap, err := runs.AddGap(runsDeps(), runs.AddGapInput{
		Repo: env.Repo, Main: env.Main, RunID: runID,
		ID: *options.id, Question: *options.question, Kind: *options.kind, Record: *options.record,
		Evidence: []string(*options.evidence), Blocks: []string(*options.blocks),
	})
	return writeRunsResult(env, map[string]any{"run": runID, "gap": gap}, err)
}

func runRunGaps(env Env, args []string) error {
	_, rest := splitPositional(args)
	flags := flagSet("run gaps")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run gaps takes no arguments")
	}
	gaps, err := runs.OpenGaps(env.Main)
	return writeRunsResult(env, map[string]any{"gaps": gaps}, err)
}

type runGapResolveOptions struct {
	record *string
}

func runGapResolveFlags(flags *flag.FlagSet) *runGapResolveOptions {
	return &runGapResolveOptions{record: flags.String("record", "", "the record that resolves this gap — must exist and be accepted")}
}

func runRunGapResolve(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run gap resolve")
	options := runGapResolveFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	runID, gapID, err := twoArguments("run gap resolve", subject, "a run id and a gap id")
	if err != nil {
		return err
	}
	gap, err := runs.ResolveGap(runs.ResolveGapInput{
		Repo: env.Repo, Main: env.Main, RunID: runID, GapID: gapID, Record: *options.record,
	})
	return writeRunsResult(env, map[string]any{"run": runID, "gap": gap}, err)
}

func runRunStatus(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("run status")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("run status", subject, "a run id")
	if err != nil {
		return err
	}
	out, err := runs.Status(runsDeps(), env.Repo, env.Main, id)
	if err != nil {
		return err
	}
	report := map[string]any{
		"run":   out.Run,
		"tasks": out.Tasks,
		"drift": map[string]any{
			"changed": out.Changed,
			"added":   out.Added,
			"removed": out.Removed,
		},
	}
	if out.Merge != "" {
		report["merge"] = out.Merge
	}
	return env.WriteJSON(report)
}

// runRunList reports every run under .openrecord/runs/ (runs.List).
func runRunList(env Env, args []string) error {
	_, rest := splitPositional(args)
	flags := flagSet("run list")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	if leftover := flags.Args(); len(leftover) > 0 {
		return Errorf(finding.CodeUsage, "run list takes no arguments")
	}
	entries, err := runs.List(runsDeps(), env.Repo, env.Main)
	return writeRunsResult(env, map[string]any{"runs": entries}, err)
}

func runRunClose(env Env, args []string) error {
	return endRun(env, args, "run close", false)
}

func runRunAbandon(env Env, args []string) error {
	return endRun(env, args, "run abandon", true)
}

func endRun(env Env, args []string, name string, abandon bool) error {
	subject, rest := splitPositional(args)
	flags := flagSet(name)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument(name, subject, "a run id")
	if err != nil {
		return err
	}
	out, err := runs.End(runsDeps(), runs.EndInput{Main: env.Main, RunID: id, Name: name, Abandon: abandon})
	if err != nil {
		return err
	}
	report := map[string]any{"run": id, "state": out.State}
	if out.WorktreeRemoved != "" {
		report["worktree_removed"] = out.WorktreeRemoved
	}
	if out.BranchDeleted != "" {
		report["branch_deleted"] = out.BranchDeleted
	}
	if out.BranchKept != "" {
		report["branch_kept"] = out.BranchKept
	}
	return env.WriteJSON(report)
}

// prepareCommand reads the one positional argument both `workspace prepare`
// subcommands take: the command itself, given as a single quoted argument.
func prepareCommand(name string, args []string) (string, error) {
	if len(args) != 1 {
		return "", Errorf(finding.CodeUsage, "%s takes exactly one command, quoted as one argument (e.g. \"npm ci\"), got %d", name, len(args))
	}
	command := strings.TrimSpace(args[0])
	if command == "" {
		return "", Errorf(finding.CodeUsage, "%s: the command is empty", name)
	}
	return command, nil
}

func runWorkspacePrepareAdd(env Env, args []string) error {
	command, err := prepareCommand("workspace prepare add", args)
	if err != nil {
		return err
	}
	prepare, err := runs.AddPrepare(env.Repo, command)
	return writeRunsResult(env, map[string]any{"prepare": prepare}, err)
}

func runWorkspacePrepareRemove(env Env, args []string) error {
	command, err := prepareCommand("workspace prepare remove", args)
	if err != nil {
		return err
	}
	prepare, err := runs.RemovePrepare(env.Repo, command)
	return writeRunsResult(env, map[string]any{"prepare": prepare}, err)
}
