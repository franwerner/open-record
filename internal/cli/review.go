package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/search"
)

type reviewMarkOptions struct {
	verdict *string
}

func reviewMarkFlags(flags *flag.FlagSet) *reviewMarkOptions {
	return &reviewMarkOptions{
		verdict: flags.String("verdict", "", "governs, contradicts or unrelated"),
	}
}

func runReviewMark(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("review mark")
	options := reviewMarkFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	id, path, err := twoArguments("review mark", subject, "a search id and a record path")
	if err != nil {
		return err
	}
	verdict := strings.TrimSpace(*options.verdict)
	if verdict == "" {
		return Errorf(finding.CodeUsage, "review mark needs --verdict")
	}

	completedAt, err := search.ReviewMark(reviewDeps(), env.Main, id, path, verdict)
	if err != nil {
		return err
	}
	return env.WriteJSON(map[string]any{
		"id":           id,
		"path":         path,
		"verdict":      verdict,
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
