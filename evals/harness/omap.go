package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// OMap is a map that keeps the order its keys were first set in, as a JavaScript object does. The case
// files, the history's JSON and the raw results are read and written in that order: a report's columns
// follow the case file, and a comparison follows the cells of the run recorded after.
type OMap[V any] struct {
	keys []string
	vals map[string]V
}

// NewOMap returns an empty ordered map.
func NewOMap[V any]() *OMap[V] {
	return &OMap[V]{vals: map[string]V{}}
}

// Set sets k to v; a key already set keeps its place.
func (m *OMap[V]) Set(k string, v V) {
	if m.vals == nil {
		m.vals = map[string]V{}
	}
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

// Get returns the value of k and whether it is set.
func (m *OMap[V]) Get(k string) (V, bool) {
	if m == nil {
		var zero V
		return zero, false
	}
	v, ok := m.vals[k]
	return v, ok
}

// Has reports whether k is set.
func (m *OMap[V]) Has(k string) bool {
	_, ok := m.Get(k)
	return ok
}

// Keys returns the keys in order.
func (m *OMap[V]) Keys() []string {
	if m == nil {
		return nil
	}
	return append([]string(nil), m.keys...)
}

// Len is the number of keys.
func (m *OMap[V]) Len() int {
	if m == nil {
		return 0
	}
	return len(m.keys)
}

// MarshalJSON writes the map as a JSON object, its keys in order.
func (m *OMap[V]) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	if m != nil {
		for i, k := range m.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			key, err := marshal(k)
			if err != nil {
				return nil, err
			}
			val, err := marshal(m.vals[k])
			if err != nil {
				return nil, err
			}
			b.Write(key)
			b.WriteByte(':')
			b.Write(val)
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// UnmarshalJSON reads a JSON object, keeping its keys' order.
func (m *OMap[V]) UnmarshalJSON(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	t, err := d.Token()
	if err != nil {
		return err
	}
	if t == nil {
		return nil
	}
	if delim, ok := t.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("not a JSON object: %s", truncate(string(data), 40))
	}
	*m = OMap[V]{vals: map[string]V{}}
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return err
		}
		k, _ := t.(string)
		var v V
		if err := d.Decode(&v); err != nil {
			return err
		}
		m.Set(k, v)
	}
	_, err = d.Token()
	return err
}

// marshal is json.Marshal without HTML escaping, as JSON.stringify writes.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// MarshalIndent writes v as JSON.stringify(v, null, 1) does: one space of indentation, no HTML escaping and
// no newline at the end.
func MarshalIndent(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
