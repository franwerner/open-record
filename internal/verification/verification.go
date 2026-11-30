// Package verification reads the shipped verification catalogue.
//
// The catalogue is data: verification.json, embedded here, holds the
// vocabulary (the three gates, the five landings, the three classes, each with
// its meaning) and one entry per key, so `openrecord verification` can answer
// a query by decoding it rather than slicing a document. Everything inside an
// entry — the question, the mechanism, the examples — is prose a person or an
// agent reads; nothing here interprets it.
package verification

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed verification.json
var source []byte

// Gate names one of the three doors the catalogue is organised behind.
type Gate string

const (
	GateFunctional Gate = "functional"
	GateQuality    Gate = "quality"
	GateDecisions  Gate = "decisions"
)

// GateInfo is one gate of the vocabulary: what keys it, and the note that
// applies to every entry behind it.
type GateInfo struct {
	ID      Gate   `json:"id"`
	Title   string `json:"title"`
	KeyedBy string `json:"keyed_by"`
	Example string `json:"example"`
	Note    string `json:"note"`
}

// Land is one value an entry's `lands` can take, and how the checks registry
// sees it.
type Land struct {
	ID             string `json:"id"`
	Means          string `json:"means"`
	ChecksRegistry string `json:"checks_registry"`
}

// Class is one value an entry's `class` can take, and when it is assigned.
type Class struct {
	ID           string `json:"id"`
	Means        string `json:"means"`
	AssignedWhen string `json:"assigned_when"`
}

// Entry is one key of the catalogue. Question is empty for gate 3, whose
// question lives with the concern topic. ClassNote qualifies the class when
// the entry needs to say why it is what it is.
type Entry struct {
	Key           string   `json:"key"`
	Gate          Gate     `json:"gate"`
	Question      string   `json:"question,omitempty"`
	BindsTo       string   `json:"binds_to"`
	RecordMustSay string   `json:"record_must_say"`
	Mechanism     string   `json:"mechanism"`
	Lands         string   `json:"lands"`
	Class         string   `json:"class"`
	ClassNote     string   `json:"class_note,omitempty"`
	Examples      []string `json:"examples"`
}

// Catalogue is the decoded file, plus indexes for lookups.
type Catalogue struct {
	Gates   []GateInfo `json:"gates"`
	Lands   []Land     `json:"lands"`
	Classes []Class    `json:"classes"`
	Entries []Entry    `json:"entries"`

	byKey  map[string]Entry
	byGate map[Gate][]string
}

var (
	once    sync.Once
	loaded  *Catalogue
	loadErr error
)

// Load decodes the shipped catalogue once and caches the result.
func Load() *Catalogue {
	once.Do(func() {
		loaded, loadErr = decode(source)
	})
	return loaded
}

// LoadErr reports whether the embedded file could not be decoded — only
// possible if it was shipped malformed, which the package tests rule out.
func LoadErr() error {
	Load()
	return loadErr
}

func decode(raw []byte) (*Catalogue, error) {
	cat := &Catalogue{}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(cat)
	if err != nil {
		cat = &Catalogue{}
	}
	cat.byKey = map[string]Entry{}
	cat.byGate = map[Gate][]string{}
	for _, entry := range cat.Entries {
		cat.byKey[entry.Key] = entry
		cat.byGate[entry.Gate] = append(cat.byGate[entry.Gate], entry.Key)
	}
	return cat, err
}

// Gates lists the three gates, in catalogue order.
func Gates() []GateInfo { return append([]GateInfo(nil), Load().Gates...) }

// Lands lists the five landing values, in catalogue order.
func Lands() []Land { return append([]Land(nil), Load().Lands...) }

// Classes lists the three classes, in catalogue order.
func Classes() []Class { return append([]Class(nil), Load().Classes...) }

// Entries lists every entry, in catalogue order.
func Entries() []Entry { return append([]Entry(nil), Load().Entries...) }

// LookupGate returns one gate by id, case-insensitively.
func LookupGate(id string) (GateInfo, bool) {
	for _, gate := range Load().Gates {
		if string(gate.ID) == strings.ToLower(id) {
			return gate, true
		}
	}
	return GateInfo{}, false
}

// Lookup returns one entry by key, case-insensitively.
func Lookup(key string) (Entry, bool) {
	entry, ok := Load().byKey[strings.ToLower(key)]
	return entry, ok
}

// Keys lists every key in the catalogue, in file order (gate 1, then gate 2,
// then gate 3).
func Keys() []string {
	out := []string{}
	for _, entry := range Load().Entries {
		out = append(out, entry.Key)
	}
	return out
}

// KeysForGate lists one gate's keys, in file order.
func KeysForGate(gate Gate) []string {
	return append([]string{}, Load().byGate[gate]...)
}

// GateFor guesses which gate an unrecognised key was probably meant for, from
// its shape alone, so an unknown-key error can list that gate's keys instead
// of every key in the catalogue.
//
// Gate 1 and gate 3 keys share one shape (prefix/rest), but draw their
// prefixes from two disjoint vocabularies — a functional spec type, or a
// concern — so a prefix match against either settles it. Gate 2's keys are
// the only ones with no "/" at all (`rule`, gate 1's one exception, is checked
// first for exactly that reason); a bare word that is not `rule` is read as a
// quality attribute, misspelled. ok is false only when the key has a "/" but
// its prefix matches neither vocabulary — the signal to list every key rather
// than guessing wrong.
func GateFor(key string) (Gate, bool) {
	cat := Load()
	key = strings.ToLower(key)

	if key == "rule" {
		return GateFunctional, true
	}

	prefix, _, hasSlash := strings.Cut(key, "/")
	if prefixSet(cat.byGate[GateFunctional])[prefix] {
		return GateFunctional, true
	}
	if prefixSet(cat.byGate[GateDecisions])[prefix] {
		return GateDecisions, true
	}
	if !hasSlash {
		return GateQuality, true
	}
	return "", false
}

func prefixSet(keys []string) map[string]bool {
	set := map[string]bool{}
	for _, key := range keys {
		prefix, _, _ := strings.Cut(key, "/")
		set[prefix] = true
	}
	return set
}
