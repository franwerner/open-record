package cli

import (
	"fmt"

	"github.com/franwerner/open-record/internal/governance"
)

func runDiagram(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("diagram")
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	target, err := oneArgument("diagram", subject, "a spec path")
	if err != nil {
		return err
	}
	diagram, err := governance.RenderDiagram(env.Repo, target)
	if err != nil {
		return err
	}
	if len(diagram.Rejected) > 0 {
		return writeRejected(env, "rendered", diagram.Path, diagram.Rejected)
	}
	fmt.Fprint(env.Stdout, diagram.Mermaid)
	return nil
}
