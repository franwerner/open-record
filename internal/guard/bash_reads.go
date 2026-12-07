package guard

import (
	pathpkg "path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/internal/store"
)

// bashRead is what a shell command reads in the store (task 27): the
// records it opens (store-relative) and whether it reads a whole folder of
// records — a recursive grep, a find, a glob — which is always denied.
type bashRead struct {
	Records []string
	Folder  bool
}

// harmlessRedirect is a redirection that writes nowhere a file lives: a
// stream sent to /dev/null or duplicated onto another. Neither is a read nor
// a write of the store.
var harmlessRedirect = regexp.MustCompile(`(?:&|\d*)>>?\s*/dev/null|\d*>&\d+`)

// bashReaders print or search what they are given; bashPatternFirst take a
// pattern or script before their paths.
var (
	bashReaders = map[string]bool{
		"cat": true, "head": true, "tail": true, "sed": true, "awk": true, "less": true, "more": true,
		"nl": true, "bat": true, "grep": true, "egrep": true, "fgrep": true, "rg": true, "find": true,
	}
	bashPatternFirst = map[string]bool{"sed": true, "awk": true, "grep": true, "egrep": true, "fgrep": true, "rg": true}
	bashPrefixes     = map[string]bool{"do": true, "then": true, "else": true, "elif": true, "!": true, "{": true, "(": true, "time": true, "sudo": true, "command": true, "exec": true}
	shellAssignment  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
)

// bashReads finds what command reads in the store. A `cd` into the store
// makes later relative paths store paths; a `for` loop's list is read when a
// reader is given its variable; git and openrecord read the store on their
// own terms and are never judged here.
func bashReads(command string) bashRead {
	var read bashRead
	storeDir := ""
	loops := map[string][]string{}
	for _, segment := range splitSegments(harmlessRedirect.ReplaceAllString(command, " ")) {
		fields := shellFields(segment)
		for len(fields) > 0 && (bashPrefixes[fields[0]] || shellAssignment.MatchString(fields[0])) {
			fields = fields[1:]
		}
		if len(fields) == 0 {
			continue
		}
		name := filepath.Base(fields[0])
		switch {
		case name == "cd":
			storeDir = ""
			if len(fields) > 1 {
				if rel, inside := storeRelativePath(strings.TrimSuffix(fields[1], "/") + "/"); inside && strings.HasPrefix(rel, store.Root) {
					storeDir = strings.TrimSuffix(rel, "/")
				}
			}
			continue
		case name == "for" && len(fields) > 2 && fields[2] == "in":
			var items []string
			for _, item := range fields[3:] {
				items = append(items, inStore(item, storeDir))
			}
			loops[fields[1]] = items
			continue
		case !bashReaders[name]:
			continue
		}
		read.judgeReader(name, fields[1:], storeDir, loops)
	}
	return read
}

// runsGuardHook finds a command that runs one of the guard's own hooks
// (`openrecord run guard …`, or its old name `openrecord hook …`). Those are
// Claude Code's to call: an agent running one by hand could forge an event,
// and `run guard prompt` would grant it any record.
func runsGuardHook(command string) bool {
	for _, segment := range splitSegments(command) {
		fields := shellFields(segment)
		for len(fields) > 0 && (bashPrefixes[fields[0]] || shellAssignment.MatchString(fields[0])) {
			fields = fields[1:]
		}
		if len(fields) == 0 || filepath.Base(fields[0]) != "openrecord" {
			continue
		}
		var words []string
		for index := 1; index < len(fields); index++ {
			if fields[index] == "--repo" {
				index++
				continue
			}
			if !strings.HasPrefix(fields[index], "-") {
				words = append(words, fields[index])
			}
		}
		if len(words) > 0 && words[0] == "hook" {
			return true
		}
		if len(words) > 1 && words[0] == "run" && words[1] == "guard" {
			return true
		}
	}
	return false
}

// judgeReader judges one reading command's arguments: its paths (after its
// pattern or script, before find's expression), a for loop's list when it
// is given the loop's variable, and where the shell stands when a recursive
// search names no path.
func (read *bashRead) judgeReader(name string, args []string, storeDir string, loops map[string][]string) {
	skippedPattern := !bashPatternFirst[name]
	recursive, paths, expression := name == "rg" || name == "find", 0, false
	for _, arg := range args {
		// find's paths come before its expression; what follows the first
		// option (-name '*.md', -type f) is never a path.
		if expression {
			continue
		}
		if strings.HasPrefix(arg, "-") {
			expression = name == "find"
			if arg == "--recursive" || (!strings.HasPrefix(arg, "--") && strings.ContainsAny(arg, "rR")) {
				recursive = true
			}
			continue
		}
		if !skippedPattern {
			skippedPattern = true
			continue
		}
		paths++
		if strings.Contains(arg, "$") {
			for variable, items := range loops {
				if arg == "$"+variable || arg == "${"+variable+"}" {
					for _, item := range items {
						read.judge(item)
					}
				}
			}
			continue
		}
		read.judge(inStore(arg, storeDir))
	}
	// With no path, rg, find and a recursive grep search where the shell
	// stands: inside the store, that is a folder of records.
	if recursive && paths == 0 && storeDir != "" {
		read.judge(storeDir)
	}
}

// inStore resolves a relative path against the store folder a `cd` entered.
func inStore(arg, storeDir string) string {
	if storeDir != "" && !filepath.IsAbs(arg) && !strings.Contains(arg, store.Root) {
		return pathpkg.Clean(storeDir + "/" + arg)
	}
	return arg
}

// judge adds what path reads in the store, if anything.
func (read *bashRead) judge(path string) {
	target, ok := classifyStorePath(path)
	if !ok {
		return
	}
	if target.Folder != "" || strings.ContainsAny(path, "*?[") {
		read.Folder = true
		return
	}
	read.Records = append(read.Records, target.Record)
}

// splitSegments splits a command into the simple commands it chains, pipes
// or nests (`;`, newlines, `&&`, `||`, `|`, `$(`, `)`, backticks), never
// inside quotes. A best-effort reading of the obvious shapes, like the write
// check, not a shell parser.
func splitSegments(command string) []string {
	var segments []string
	var current strings.Builder
	var quote byte
	flush := func() {
		segments = append(segments, current.String())
		current.Reset()
	}
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			current.WriteByte(c)
			continue
		}
		switch {
		case c == '\'' || c == '"':
			quote = c
			current.WriteByte(c)
		case c == ';' || c == '\n' || c == '|' || c == ')' || c == '`':
			flush()
		case c == '&' && i+1 < len(command) && command[i+1] == '&':
			flush()
			i++
		case c == '$' && i+1 < len(command) && command[i+1] == '(':
			flush()
			i++
		default:
			current.WriteByte(c)
		}
	}
	flush()
	return segments
}

// shellFields splits a simple command into its words, dropping the quotes
// around a quoted word.
func shellFields(segment string) []string {
	var fields []string
	var word strings.Builder
	inWord := false
	var quote rune
	for _, r := range segment {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			if inWord {
				fields = append(fields, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		fields = append(fields, word.String())
	}
	return fields
}
