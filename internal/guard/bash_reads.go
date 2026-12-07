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
		skippedPattern := !bashPatternFirst[name]
		for _, arg := range fields[1:] {
			if strings.HasPrefix(arg, "-") {
				continue
			}
			if !skippedPattern {
				skippedPattern = true
				continue
			}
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
	}
	return read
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
