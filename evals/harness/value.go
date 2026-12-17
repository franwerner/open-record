package harness

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// A case file is read into plain values, as the TypeScript harness read it with the yaml package: a mapping
// is an *OMap[any] (its keys in order), a sequence is []any, and a scalar is a string, an int, a float64, a
// bool or nil. Every check of a case file is written against these values.

// ParseYAML reads the first document of text. An empty document is nil.
func ParseYAML(text []byte) (any, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(text, &doc); err != nil {
		return nil, err
	}
	return FromNode(&doc)
}

// FromNode turns a YAML node into a plain value.
func FromNode(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil, nil
		}
		return FromNode(n.Content[0])
	case yaml.AliasNode:
		return FromNode(n.Alias)
	case yaml.MappingNode:
		m := NewOMap[any]()
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			if k.Tag == "!!merge" {
				if err := merge(m, v); err != nil {
					return nil, err
				}
				continue
			}
			val, err := FromNode(v)
			if err != nil {
				return nil, err
			}
			key, err := FromNode(k)
			if err != nil {
				return nil, err
			}
			m.Set(JSString(key), val)
		}
		return m, nil
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := FromNode(c)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case yaml.ScalarNode:
		if n.Tag == "!!timestamp" {
			return n.Value, nil
		}
		var v any
		if err := n.Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	}
	return nil, errors.New("unknown YAML node")
}

func merge(m *OMap[any], v *yaml.Node) error {
	nodes := []*yaml.Node{v}
	if v.Kind == yaml.SequenceNode {
		nodes = v.Content
	}
	for _, n := range nodes {
		val, err := FromNode(n)
		if err != nil {
			return err
		}
		if o, ok := val.(*OMap[any]); ok {
			for _, k := range o.Keys() {
				if !m.Has(k) {
					x, _ := o.Get(k)
					m.Set(k, x)
				}
			}
		}
	}
	return nil
}

// Object returns v as an object when JavaScript's typeof would say "object" and it is not null: a mapping,
// or a sequence seen as an object whose keys are its indexes.
func Object(v any) (*OMap[any], bool) {
	switch x := v.(type) {
	case *OMap[any]:
		if x == nil {
			return nil, false
		}
		return x, true
	case []any:
		m := NewOMap[any]()
		for i, e := range x {
			m.Set(strconv.Itoa(i), e)
		}
		return m, true
	}
	return nil, false
}

// Mapping returns v as a mapping: an object that is not a sequence.
func Mapping(v any) (*OMap[any], bool) {
	if _, isList := v.([]any); isList {
		return nil, false
	}
	return Object(v)
}

// Field returns v[k] and whether it is present, for any v (absent when v is not an object).
func Field(v any, k string) (any, bool) {
	o, ok := Object(v)
	if !ok {
		return nil, false
	}
	return o.Get(k)
}

// FieldOr is v[k] ?? def: def when absent or null.
func FieldOr(v any, k string, def any) any {
	x, ok := Field(v, k)
	if !ok || x == nil {
		return def
	}
	return x
}

// NonEmptyString reports whether v is a string other than "".
func NonEmptyString(v any) bool {
	s, ok := v.(string)
	return ok && s != ""
}

// Strings returns v as a list of strings, when it is one.
func Strings(v any) ([]string, bool) {
	xs, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		s, ok := x.(string)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

// Integer returns v as a whole number, when it is one (Number.isInteger).
func Integer(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case uint64:
		return int(x), true //nolint:gosec // G115: a count from a case file, far below the int range
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) {
			return int(x), true
		}
	}
	return 0, false
}

// JSString is String(v) in JavaScript, for the values a case file or a JSON answer holds.
func JSString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			if e != nil {
				parts[i] = JSString(e)
			}
		}
		return strings.Join(parts, ",")
	}
	return "[object Object]"
}

// Undefined is how JavaScript prints a value that is not there.
const Undefined = "undefined"

// FieldString is `${v[k]}`: "undefined" when absent.
func FieldString(v any, k string) string {
	x, ok := Field(v, k)
	if !ok {
		return Undefined
	}
	return JSString(x)
}

// Head is s cut to its first n characters, as slice(0, n) cuts a string.
func Head(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// Tail is s cut to its last n characters, as slice(-n) cuts a string.
func Tail(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

// truncate is Head, for error messages.
func truncate(s string, n int) string { return Head(s, n) }

// Round is Math.round: halves go up.
func Round(x float64) float64 { return math.Floor(x + 0.5) }

// Mean is the average of xs, rounded as Math.round does; 0 for none.
func Mean(xs []float64) int {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return int(Round(sum / float64(len(xs))))
}
