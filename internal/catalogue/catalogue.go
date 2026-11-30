// Package catalogue reads the shipped concerns.
//
// The concerns are data, embedded from concerns.json: the folder vocabulary a
// writer files a record under, the description a new level starts from, the
// boundaries that say what belongs to a neighbour or to a spec instead, and
// the topics an agent asks about. The topics name nothing — they are never
// folders.
package catalogue

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"unicode"
)

// Topic is one place a project usually has a decision worth recording.
type Topic struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

// Concern is one entry: the folder vocabulary, plus the description a new level
// starts from.
type Concern struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Boundaries  []string `json:"boundaries"`
	Topics      []Topic  `json:"topics"`
}

// Title is the default title of a level named for this concern, derived from
// its id: "data-lifecycle" becomes "Data lifecycle".
func (c Concern) Title() string {
	if c.ID == "" {
		return c.ID
	}
	runes := []rune(strings.ReplaceAll(c.ID, "-", " "))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

//go:embed concerns.json
var raw []byte

var (
	ordered []Concern
	byID    map[string]Concern
)

// load decodes the embedded catalogue once. A catalogue that does not decode
// is a build defect, caught by the package tests, so it panics rather than
// degrading into an empty vocabulary.
func load() {
	if byID != nil {
		return
	}
	var concerns []Concern
	if err := json.Unmarshal(raw, &concerns); err != nil {
		panic("catalogue: concerns.json does not decode: " + err.Error())
	}
	ordered = concerns
	byID = make(map[string]Concern, len(concerns))
	for _, concern := range concerns {
		byID[concern.ID] = concern
	}
}

// All returns the shipped concerns in catalogue order.
func All() []Concern {
	load()
	return append([]Concern(nil), ordered...)
}

// Lookup returns the catalogue entry for a name, if it has one. A name the
// catalogue does not know is not a problem — the project invents it, and the
// caller asks for a title and description instead.
func Lookup(id string) (Concern, bool) {
	load()
	concern, ok := byID[strings.ToLower(id)]
	return concern, ok
}

// LookupTopic returns one topic of one concern, if both exist.
func LookupTopic(concernID, topicID string) (Topic, bool) {
	concern, ok := Lookup(concernID)
	if !ok {
		return Topic{}, false
	}
	for _, topic := range concern.Topics {
		if topic.ID == strings.ToLower(topicID) {
			return topic, true
		}
	}
	return Topic{}, false
}

// IDs lists the shipped concerns, sorted.
func IDs() []string {
	load()
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
