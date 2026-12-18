package workflow

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/franwerner/open-record/evals/harness"
)

// Templates: a text {{name}} in a step or a check is the value of name in the example being run. A value
// that is exactly one template keeps the value's type — a mapping stays a mapping, a list a list —; a
// template among other text is replaced by the value's text, which only a text, a number or a boolean has.

var templateRef = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_-]+)\s*\}\}`)

// Resolve returns v with every template replaced by the example's data. path names v in the case file
// ("steps[0].with"), for the error; ex nil is a case without examples, where no template resolves.
func Resolve(v any, ex *Example, path string) (any, error) {
	switch x := v.(type) {
	case string:
		return resolveText(x, ex, path)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			r, err := Resolve(e, ex, fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return nil, err
			}
			out[i] = r
		}
		return out, nil
	case *harness.OMap[any]:
		if x == nil {
			return x, nil
		}
		out := harness.NewOMap[any]()
		for _, k := range x.Keys() {
			e, _ := x.Get(k)
			r, err := Resolve(e, ex, path+"."+k)
			if err != nil {
				return nil, err
			}
			out.Set(k, r)
		}
		return out, nil
	}
	return v, nil
}

func resolveText(s string, ex *Example, path string) (any, error) {
	refs := templateRef.FindAllStringSubmatchIndex(s, -1)
	if len(refs) == 0 {
		return s, nil
	}
	value := func(name string) (any, error) {
		if ex == nil {
			return nil, fmt.Errorf("%s: {{%s}} names no key: the case has no examples", path, name)
		}
		v, ok := ex.Data.Get(name)
		if !ok {
			return nil, fmt.Errorf("%s: {{%s}} names no key of example %s", path, name, ex.ID)
		}
		return v, nil
	}
	if len(refs) == 1 && refs[0][0] == 0 && refs[0][1] == len(s) {
		return value(s[refs[0][2]:refs[0][3]])
	}
	var b strings.Builder
	last := 0
	for _, r := range refs {
		name := s[r[2]:r[3]]
		v, err := value(name)
		if err != nil {
			return nil, err
		}
		switch v.(type) {
		case []any, *harness.OMap[any]:
			return nil, fmt.Errorf("%s: {{%s}} of example %s is a list or a mapping: only a value that is exactly one template can hold one", path, name, ex.ID)
		}
		b.WriteString(s[last:r[0]])
		b.WriteString(harness.JSString(v))
		last = r[1]
	}
	b.WriteString(s[last:])
	return b.String(), nil
}
