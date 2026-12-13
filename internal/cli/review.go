package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
)

type reviewMarkOptions struct {
	verdict *string
	reason  *string
}

func reviewMarkFlags(flags *flag.FlagSet) *reviewMarkOptions {
	return &reviewMarkOptions{
		verdict: flags.String("verdict", "", "governs, contradicts or unrelated"),
		reason:  flags.String("reason", "", "one line: why the record governs or contradicts the change, or why it is unrelated (required)"),
	}
}

// runReviewMark marks one record per call, and every verdict carries a
// one-line reason (task 28 S18). Every usage failure is caught before the
// stored search is read, so a refused mark writes nothing.
func runReviewMark(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("review mark")
	options := reviewMarkFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, path, err := twoArguments("review mark", append(subject, flags.Args()...), "a search id and one record path")
	if err != nil {
		return err
	}
	verdict := strings.TrimSpace(*options.verdict)
	if verdict == "" {
		return Errorf(finding.CodeUsage, "review mark needs --verdict")
	}
	reason := strings.TrimSpace(*options.reason)
	if reason == "" {
		return Errorf(finding.CodeUsage, "review mark needs --reason: one line saying why the record governs or contradicts the change, or why it is unrelated")
	}
	if strings.ContainsAny(reason, search.LineBreaks) {
		return Errorf(finding.CodeUsage, "review mark --reason is one line, got %q", reason)
	}

	completedAt, err := search.ReviewMark(reviewDeps(), env.Main, id, path, verdict, reason)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"id":           id,
		"path":         path,
		"verdict":      verdict,
		"reason":       reason,
		"completed_at": completedAt,
	})
}

// runReviewStatus never mutates: it reports the stored search, exiting
// non-zero only while a served record still lacks a verdict.
func runReviewStatus(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("review status")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, err := oneArgument("review status", subject, "a search id")
	if err != nil {
		return err
	}

	report, pending, err := search.ReviewStatus(env.Main, id)
	if err != nil {
		return err
	}
	if err := env.WriteJSON(report); err != nil {
		return err
	}
	if pending {
		return errExitWithReport
	}
	return nil
}
