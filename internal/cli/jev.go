package cli

import "github.com/franwerner/open-record/internal/setup"

// runJevStatus is `openrecord jev status` (setup.JevStatus): whether a
// search could reach Jev, reported on stdout. A report that is not ready
// exits non-zero on top of it, so a script notices without parsing prose.
func runJevStatus(env Env, args []string) error {
	flags := flagSet("jev status")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	report, err := setup.JevStatus(setupDeps(env), env.Vars)
	if err != nil {
		return err
	}
	if err := env.WriteJSON(report); err != nil {
		return err
	}
	if !report.Ready() {
		return errExitWithReport
	}
	return nil
}
