package cli

import (
	"flag"
	"os"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/records"
	"github.com/franwerner/open-record/internal/store"
)

// recordWriteFlags is what `record write` accepts. It is a function rather than
// a block inside the command so that help lists exactly what the command parses.
type recordWriteOptions struct {
	title, description, status, bodyFile *string
	body                                 *string
	components, qualifies                *repeated
	initiatedBy                          *repeated
	serves, dependsOn                    *repeated
}

func recordWriteFlags(flags *flag.FlagSet) *recordWriteOptions {
	options := &recordWriteOptions{components: &repeated{}, qualifies: &repeated{}, initiatedBy: &repeated{}, serves: &repeated{}, dependsOn: &repeated{}}
	options.title = flags.String("title", "", "the record's title")
	options.description = flags.String("description", "", "the decision or behaviour in one line")
	options.status = flags.String("status", string(store.Accepted), "accepted or pending")
	options.bodyFile = flags.String("body-file", "", "file holding the body")
	options.body = flags.String("body", "", "the body itself, inline — exclusive with --body-file")
	flags.Var(options.components, "components", "surfaces a spec reaches, repeatable — required for a spec")
	flags.Var(options.qualifies, "qualifies", "a functional spec (or spec#anchor) this quality spec qualifies, repeatable — only on a quality spec")
	flags.Var(options.initiatedBy, "initiated-by", "an actor id that starts this spec, repeatable — required on a flow or a process, forbidden otherwise")
	flags.Var(options.serves, "serves", "a spec this decision exists because of, repeatable — only on a decision")
	flags.Var(options.dependsOn, "depends-on", "a decision this one only makes sense while accepted, repeatable — only on a decision")
	return options
}

func runRecordWrite(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("record write")
	options := recordWriteFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	target, err := oneArgument("record write", subject, "a path inside the store")
	if err != nil {
		return err
	}
	body, given, err := readBodyFlag(flags, *options.bodyFile, *options.body)
	if err != nil {
		return err
	}
	if !given {
		return Errorf(finding.CodeUsage, "record write needs --body or --body-file")
	}
	written, rejected, err := records.Write(env.Repo, records.WriteInput{
		Target: target,
		Fields: records.Fields{
			Title:       *options.title,
			Description: *options.description,
			Status:      *options.status,
			Components:  *options.components,
			Qualifies:   *options.qualifies,
			InitiatedBy: *options.initiatedBy,
			Serves:      *options.serves,
			DependsOn:   *options.dependsOn,
		},
		Body: string(body),
	})
	return writeRecordResult(env, "written", map[string]any{}, written, rejected, err)
}

// writeRecordResult writes what `record write` and `record edit` report:
// the findings that stopped them under verb, or output with the saved path
// under verb and the kind-specific fields — anchors and served_by on a spec,
// dependents on a decision.
func writeRecordResult(env Env, verb string, output map[string]any, written records.Written, rejected []finding.Finding, err error) error {
	if err != nil {
		return err
	}
	if len(rejected) > 0 {
		return writeRejected(env, verb, written.Path, rejected)
	}
	output[verb] = written.Path
	output["warnings"] = written.Warnings
	if written.Spec {
		output["anchors"] = written.Anchors
		output["served_by"] = written.ServedBy
	} else {
		output["dependents"] = written.Dependents
	}
	return env.WriteJSON(output)
}

type recordEditOptions struct {
	section, bodyFile, title, description, status *string
	body                                          *string
	components, qualifies                         *repeated
	initiatedBy                                   *repeated
	serves, dependsOn                             *repeated
}

func recordEditFlags(flags *flag.FlagSet) *recordEditOptions {
	options := &recordEditOptions{components: &repeated{}, qualifies: &repeated{}, initiatedBy: &repeated{}, serves: &repeated{}, dependsOn: &repeated{}}
	options.section = flags.String("section", "", "the heading to replace, e.g. \"## Alternatives\"")
	options.bodyFile = flags.String("body-file", "", "file holding the new section contents")
	options.body = flags.String("body", "", "the new section contents, inline — exclusive with --body-file")
	options.title = flags.String("title", "", "replace the title")
	options.description = flags.String("description", "", "replace the description")
	options.status = flags.String("status", "", "replace the status")
	flags.Var(options.components, "components", "replace the surfaces a spec reaches")
	flags.Var(options.qualifies, "qualifies", "replace the functional spec(s) this quality spec qualifies")
	flags.Var(options.initiatedBy, "initiated-by", "replace the actor(s) that start this spec")
	flags.Var(options.serves, "serves", "replace the spec(s) this decision exists because of")
	flags.Var(options.dependsOn, "depends-on", "replace the decision(s) this one depends on")
	return options
}

func runRecordEdit(env Env, args []string) error {
	subject, rest := splitPositional(args)
	flags := flagSet("record edit")
	options := recordEditFlags(flags)
	if err := parseFlags(flags, rest); err != nil {
		return err
	}
	target, err := oneArgument("record edit", subject, "a path inside the store")
	if err != nil {
		return err
	}
	// Read only when the use case asks, once the record is found and trusted —
	// the order the edit has always checked them in.
	readBody := func() (string, bool, error) {
		body, given, err := readBodyFlag(flags, *options.bodyFile, *options.body)
		return string(body), given, err
	}
	written, rejected, err := records.Edit(env.Repo, records.EditInput{
		Target:   target,
		Section:  *options.section,
		ReadBody: readBody,
		Fields: records.Fields{
			Title:       *options.title,
			Description: *options.description,
			Status:      *options.status,
			Components:  *options.components,
			Qualifies:   *options.qualifies,
			InitiatedBy: *options.initiatedBy,
			Serves:      *options.serves,
			DependsOn:   *options.dependsOn,
		},
	})
	return writeRecordResult(env, "edited", map[string]any{"section": *options.section}, written, rejected, err)
}

// writeRejected reports why nothing was written. The findings go to stdout in
// the same shape validate uses, so a caller reads one vocabulary whenever it
// finds out.
//
// The verb is the caller's, not this function's: an edit that reports its
// failure under "written" leaves anything watching for "edited" seeing neither
// success nor failure.
func writeRejected(env Env, verb, path string, findings []finding.Finding) error {
	if err := env.WriteJSON(map[string]any{
		verb:       nil,
		"path":     path,
		"findings": findings,
	}); err != nil {
		return err
	}
	return errExitWithReport
}

// readBodyFlag reads a record body from --body (inline) or --body-file,
// never both. Inline exists for a guarded session: under `protect` a call
// leaves the sandbox only when every command in it is openrecord, so a
// `--body-file <(...)` process substitution keeps it sandboxed and the
// write fails. given is false when neither flag was passed.
func readBodyFlag(flags *flag.FlagSet, bodyFile, body string) ([]byte, bool, error) {
	inline := flagWasSet(flags, "body")
	switch {
	case inline && bodyFile != "":
		return nil, false, Errorf(finding.CodeUsage, "--body and --body-file are exclusive; give the body one way")
	case inline:
		return []byte(body), true, nil
	case bodyFile != "":
		raw, err := os.ReadFile(bodyFile)
		if err != nil {
			return nil, false, Errorf(finding.CodeUsage, "read %s: %v", bodyFile, err)
		}
		return raw, true, nil
	}
	return nil, false, nil
}
