package cli

import (
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verify"
)

// runConcerns answers from the embedded catalogue, always as JSON:
//
//	concerns                 the id and description of every concern
//	concerns ID              one concern, with its boundaries and topics
//	concerns ID/TOPIC        one topic of one concern
func runConcerns(env Env, args []string) error {
	flags := flagSet("concerns")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	rest := flags.Args()
	if len(rest) > 1 {
		return Errorf(finding.CodeUsage, "concerns takes at most one ID or ID/TOPIC, got %q", rest)
	}

	if len(rest) == 0 {
		return env.WriteJSON(verify.ConcernList())
	}
	answer, err := verify.Concern(rest[0])
	if err != nil {
		return err
	}
	return env.WriteJSON(answer)
}
