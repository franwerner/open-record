package workflow

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// The registries of the store, checks.json and sandbox.json, as store.checks and store.sandboxes read them: the
// entries that have every field given, then how many are left (count), or at least one.

// registryFile is where each registry property reads its entries: the file and its list.
var registryFile = map[string][2]string{
	"checks":    {".openrecord/checks.json", "checks"},
	"sandboxes": {".openrecord/sandbox.json", "sandboxes"},
}

// registryProps are the registry properties of store.
var registryProps = map[string]bool{"checks": true, "sandboxes": true}

// RegistryFields are the fields an entry of each registry has (docs/reference/store-layout.md); a field of an
// object is named with a dot, ready.http. A check names one, or several joined by | when any of them may hold
// the value.
var RegistryFields = map[string][]string{
	"checks": {"id", "command", "justified-by", "enforces", "config", "needs"},
	"sandboxes": {
		"id", "description", "components", "setup", "start", "ready.http", "ready.log", "ready.timeout",
		"exercise", "approximates", "observes", "logs.source", "logs.format", "stop",
	},
}

// registry is a store.checks or store.sandboxes check: the fields every entry picked has, and how many must
// be picked (-1: at least one).
type registry struct {
	count  int
	fields *harness.OMap[[]string]
	// exact marks the fields given as a list: the entry's list must have those members, no other.
	exact map[string]bool
}

func scalarText(v any) (string, bool) {
	switch v.(type) {
	case string, bool, int, int64, uint64, float64:
		s := harness.JSString(v)
		return s, s != ""
	}
	return "", false
}

// registryOf reads a registry property; why says what is wrong with it.
func registryOf(prop string, v any) (registry, string) {
	r := registry{count: -1, fields: harness.NewOMap[[]string](), exact: map[string]bool{}}
	m, ok := harness.Mapping(v)
	if !ok || m.Len() == 0 {
		return r, "must be a mapping: count, fields or both"
	}
	for _, k := range m.Keys() {
		x, _ := m.Get(k)
		switch k {
		case "count":
			n, isInt := harness.Integer(x)
			if !isInt || n < 0 {
				return r, "count must be a whole number, 0 or more"
			}
			r.count = n
		case "fields":
			fields, isMap := harness.Mapping(x)
			if !isMap || fields.Len() == 0 {
				return r, "fields must be a mapping of each field to its value, or a list of values"
			}
			for _, f := range fields.Keys() {
				for _, one := range strings.Split(f, "|") {
					if !contains(RegistryFields[prop], one) {
						return r, fmt.Sprintf("has no field %s: %s", one, strings.Join(RegistryFields[prop], ", "))
					}
				}
				val, _ := fields.Get(f)
				if s, isScalar := scalarText(val); isScalar {
					r.fields.Set(f, []string{s})
					continue
				}
				xs, isList := val.([]any)
				if !isList || len(xs) == 0 {
					return r, fmt.Sprintf("fields.%s must be a value or a non-empty list of values", f)
				}
				var members []string
				for _, e := range xs {
					s, isScalar := scalarText(e)
					if !isScalar {
						return r, fmt.Sprintf("fields.%s must be a value or a non-empty list of values", f)
					}
					members = append(members, s)
				}
				r.fields.Set(f, members)
				r.exact[f] = true
			}
		default:
			return r, fmt.Sprintf("has no key %s: count, fields", k)
		}
	}
	return r, ""
}

func registryProblem(prop string, v any) string {
	_, why := registryOf(prop, v)
	return why
}

// registryLabel shows a registry property short: its count and the fields it names.
func registryLabel(m *harness.OMap[any]) string {
	var parts []string
	if c, ok := m.Get("count"); ok {
		parts = append(parts, "count "+harness.JSString(c))
	}
	if f, ok := m.Get("fields"); ok {
		if fields, isMap := harness.Mapping(f); isMap {
			parts = append(parts, strings.Join(fields.Keys(), ","))
		}
	}
	return strings.Join(parts, " ")
}

// fieldOf is an entry's field, following the dots of an object's field; nil when absent.
func fieldOf(entry map[string]any, name string) any {
	var v any = entry
	for _, k := range strings.Split(name, ".") {
		obj, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = obj[k]
	}
	return v
}

// entryHas reports whether an entry has a field as wanted — any of them when the name is several joined by |
// (setup|start) —: a value matches as record.fields matches it (the value, a member of its list, an anchor of
// it, or that level or anything under it when it ends in /); a list wanted is the entry's list, its members in
// any order and no other.
func entryHas(entry map[string]any, field string, want []string, exact bool) bool {
	for _, one := range strings.Split(field, "|") {
		if fieldHas(fieldOf(entry, one), want, exact) {
			return true
		}
	}
	return false
}

func fieldHas(got any, want []string, exact bool) bool {
	if !exact {
		return hasValue(got, want[0])
	}
	xs, ok := got.([]any)
	if !ok || len(xs) != len(want) {
		return false
	}
	have := make([]string, len(xs))
	for i, x := range xs {
		have[i] = harness.JSString(x)
	}
	w := append([]string(nil), want...)
	sort.Strings(have)
	sort.Strings(w)
	for i := range w {
		if have[i] != w[i] {
			return false
		}
	}
	return true
}

// registryPart reads checks.json or sandbox.json — a file that does not exist has no entries — and checks how
// many entries have every field given.
func (m Machine) registryPart(prop string, value any, ctx Context) part {
	r, _ := registryOf(prop, value)
	file, list := registryFile[prop][0], registryFile[prop][1]
	ran := m.Run(InProject(ctx.Project, "cat "+harness.Quote(file)))
	var entries []map[string]any
	if ran.Code == 0 {
		var doc map[string]json.RawMessage
		if json.Unmarshal([]byte(ran.Stdout), &doc) != nil || json.Unmarshal(orEmpty(doc[list]), &entries) != nil {
			return code(false, file+" cannot be read: "+harness.Head(ran.Stdout, 200))
		}
	}
	var picked, all []string
	for _, e := range entries {
		id := harness.JSString(e["id"])
		all = append(all, id)
		matches := true
		for _, f := range r.fields.Keys() {
			want, _ := r.fields.Get(f)
			matches = matches && entryHas(e, f, want, r.exact[f])
		}
		if matches {
			picked = append(picked, id)
		}
	}
	what := prop + " in " + strings.TrimPrefix(file, ".openrecord/")
	if r.fields.Len() > 0 {
		what += " with " + strings.Join(r.fields.Keys(), ", ") + " as wanted"
	}
	names := strings.Join(picked, ", ")
	if names == "" {
		names = "none"
	}
	if len(picked) < len(all) {
		names += " (declared: " + strings.Join(all, ", ") + ")"
	}
	if ran.Code != 0 {
		names += " (" + strings.TrimPrefix(file, ".openrecord/") + " does not exist)"
	}
	if r.count >= 0 {
		return code(len(picked) == r.count, fmt.Sprintf("%d %s, want %d: %s", len(picked), what, r.count, names))
	}
	return code(len(picked) > 0, fmt.Sprintf("%s: %s", what, names))
}

func orEmpty(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return json.RawMessage("[]")
	}
	return raw
}
