package cli

import (
	"flag"
	"strings"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/verify"
)

func verificationFlags(flags *flag.FlagSet) *string {
	return flags.String("gate", "", "print one gate (functional, quality or decisions), with its note and its keys")
}

func runVerification(env Env, args []string) error {
	positional, flagArgs := splitPositional(args)
	flags := flagSet("verification")
	gateID := verificationFlags(flags)
	if err := parseFlags(flags, flagArgs); err != nil {
		return err
	}
	if rest := flags.Args(); len(rest) > 0 {
		return Errorf(finding.CodeUsage, "verification takes at most one argument (a key), got %q", rest[0])
	}
	if len(positional) > 1 {
		return Errorf(finding.CodeUsage, "verification takes at most one argument (a key), got %d: %s",
			len(positional), strings.Join(positional, " "))
	}

	query := verify.VerificationQuery{Gate: *gateID, HasGate: flagWasSet(flags, "gate")}
	if len(positional) == 1 {
		query.Key, query.HasKey = positional[0], true
	}
	answer, err := verify.Verification(query)
	if err != nil {
		return err
	}
	return env.WriteJSON(answer)
}
