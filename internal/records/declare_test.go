package records

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

func TestAddComponentRefusals(t *testing.T) {
	cases := []struct {
		name, id           string
		paths              []string
		title, description string
		want               string
	}{
		{"no path", "cli", nil, "t", "d", "component add needs at least one --path"},
		{"no description", "cli", []string{"src/cli"}, "t", " ", "component add needs --title and --description"},
		{"already declared", "API", []string{"src/x"}, "t", "d", `"API" is already declared; edit .openrecord/components.json or remove it first`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := fixtureStore(t)
			before := snapshot(t, repo)
			_, err := AddComponent(repo, c.id, c.paths, c.title, c.description)
			usage(t, err, c.want)
			assertUnchanged(t, before, snapshot(t, repo))
		})
	}
}

func TestAddComponentWritesItsIndex(t *testing.T) {
	repo := fixtureStore(t)
	added, err := AddComponent(repo, "cli", []string{"src/cli"}, "CLI", "the command line")
	if err != nil {
		t.Fatal(err)
	}
	if added.Index != "decisions/cli/INDEX.md" || !reflect.DeepEqual(added.Paths, []string{"src/cli"}) {
		t.Errorf("added = %#v", added)
	}
	if !strings.Contains(read(t, repo, "decisions/cli/INDEX.md"), "the command line") {
		t.Errorf("index not written")
	}
}

func TestComponentsRefuseATamperedFile(t *testing.T) {
	repo := fixtureStore(t)
	tamper(t, repo, "components.json", `"src/web"`, `"src/www"`)
	before := snapshot(t, repo)
	if _, err := AddComponent(repo, "cli", []string{"src/cli"}, "t", "d"); err == nil {
		t.Errorf("add wrote over a tampered components.json")
	}
	if _, err := EditComponent(repo, "api", "t", ""); err == nil {
		t.Errorf("edit wrote over a tampered components.json")
	}
	if err := RemoveComponent(repo, "web"); err == nil {
		t.Errorf("remove wrote over a tampered components.json")
	}
	assertUnchanged(t, before, snapshot(t, repo))
}

func TestEditComponentReplacesOnlyWhatIsGiven(t *testing.T) {
	repo := fixtureStore(t)
	index, err := EditComponent(repo, "api", "Server", "")
	if err != nil {
		t.Fatal(err)
	}
	if index.Title != "Server" || index.Description != "the server" {
		t.Errorf("index = %#v", index)
	}
	_, err = EditComponent(repo, "nope", "x", "")
	usage(t, err, `"nope" is not declared`)
}

func TestRemoveComponent(t *testing.T) {
	repo := fixtureStore(t)
	before := snapshot(t, repo)
	err := RemoveComponent(repo, "api")
	usage(t, err, `"api" is still referenced by 2 file(s) and was not removed: decisions/api/data/storage.md, specs/flow/upload.md`)
	assertUnchanged(t, before, snapshot(t, repo))

	if err := RemoveComponent(repo, "web"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(storeFile(repo, "decisions/web")); !os.IsNotExist(err) {
		t.Errorf("decisions/web still exists: %v", err)
	}
	set, err := store.LoadComponents(repo)
	if err != nil || set.Has("web") {
		t.Errorf("web still declared: %v", err)
	}
}

func TestComponentOwners(t *testing.T) {
	repo := fixtureStore(t)
	owners, err := ComponentOwners(repo, "src/api/handler.go")
	if err != nil {
		t.Fatal(err)
	}
	want := Owners{Found: true, Owner: "api", Map: "decisions/api", Specs: []string{flowSpec}}
	if !reflect.DeepEqual(owners, want) {
		t.Errorf("owners = %#v, want %#v", owners, want)
	}

	owners, err = ComponentOwners(repo, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	if owners.Found || owners.Specs == nil || !reflect.DeepEqual(owners.Declared, []string{"api", "web"}) {
		t.Errorf("unowned path: %#v", owners)
	}
}

func TestAddActorRefusals(t *testing.T) {
	cases := []struct {
		name  string
		actor store.Actor
		want  string
	}{
		{"unknown kind", store.Actor{ID: "bot", Kind: "robot", Description: "d"}, "actor add needs --kind, one of human, external-system, time"},
		{"no description", store.Actor{ID: "bot", Kind: store.ActorHuman}, "actor add needs --description"},
		{"already declared", store.Actor{ID: "Visitor", Kind: store.ActorHuman, Description: "d"}, `"Visitor" is already declared`},
		{"alias given twice", store.Actor{ID: "bot", Kind: store.ActorHuman, Description: "d", Aliases: []string{"b", "B"}}, `alias "B" is given more than once`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := fixtureStore(t)
			before := snapshot(t, repo)
			usage(t, AddActor(repo, c.actor), c.want)
			assertUnchanged(t, before, snapshot(t, repo))
		})
	}
}

func TestEditActor(t *testing.T) {
	repo := fixtureStore(t)
	must(t, func() error {
		return AddActor(repo, store.Actor{ID: "admin", Kind: store.ActorHuman, Description: "d", Aliases: []string{"operator"}})
	})
	before := snapshot(t, repo)

	// A flow's initiator must be someone who can start it; a clock is not.
	_, err := EditActor(repo, "visitor", store.ActorTime, "", nil)
	usage(t, err, `changing "visitor" to kind "time" would break initiated-by on 1 file(s): specs/flow/upload.md`)
	_, err = EditActor(repo, "visitor", "", "", []string{"Operator"})
	usage(t, err, `alias "Operator" is already used by "admin"`)
	_, err = EditActor(repo, "ghost", "", "x", nil)
	usage(t, err, `"ghost" is not declared`)
	assertUnchanged(t, before, snapshot(t, repo))

	actor, err := EditActor(repo, "admin", "", "runs the place", []string{"operator", "root"})
	if err != nil {
		t.Fatal(err)
	}
	want := store.Actor{ID: "admin", Kind: store.ActorHuman, Description: "runs the place", Aliases: []string{"operator", "root"}}
	if !reflect.DeepEqual(actor, want) {
		t.Errorf("actor = %#v, want %#v", actor, want)
	}
}

func TestRemoveActor(t *testing.T) {
	repo := fixtureStore(t)
	before := snapshot(t, repo)
	usage(t, RemoveActor(repo, "visitor"), `"visitor" is still referenced by 1 file(s) and was not removed: specs/flow/upload.md`)
	assertUnchanged(t, before, snapshot(t, repo))

	must(t, func() error {
		return AddActor(repo, store.Actor{ID: "admin", Kind: store.ActorHuman, Description: "d"})
	})
	if err := RemoveActor(repo, "admin"); err != nil {
		t.Fatal(err)
	}
	set, err := store.LoadActors(repo)
	if err != nil || set.Has("admin") {
		t.Errorf("admin still declared: %v", err)
	}
}

func TestAddLevel(t *testing.T) {
	repo := fixtureStore(t)
	added, err := AddLevel(repo, "specs/rule", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if added.Source != "shipped" || added.Index.Title != "Rule" || added.Coordinate != "specs/rule" {
		t.Errorf("spec type: %#v", added)
	}
	concern := "structure"
	added, err = AddLevel(repo, "decisions/web/"+concern, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if added.Source != "catalogue" || added.Index.Title == "" {
		t.Errorf("concern: %#v", added)
	}
	added, err = AddLevel(repo, "decisions/web/"+concern+"/cache", "Cache", "caching")
	if err != nil {
		t.Fatal(err)
	}
	if added.Source != "given" || !strings.Contains(read(t, repo, "decisions/web/structure/cache/INDEX.md"), "caching") {
		t.Errorf("subgroup: %#v", added)
	}
}

func TestAddLevelRefusals(t *testing.T) {
	cases := []struct {
		raw, title, description string
		code, want              string
	}{
		{"decisions", "", "", finding.CodeUsage, `"decisions" names a store, not a level`},
		{"decisions/api", "t", "d", finding.CodeUsage, `"decisions/api" is a component`},
		{"decisions/ghost/data", "t", "d", finding.CodeOrphanComponent, `"ghost" is not a declared component`},
		{"specs/flow/a/b", "t", "d", "", ""},
		{"specs/flow", "", "", finding.CodeUsage, "specs/flow/INDEX.md already exists"},
		{"specs/flow/group", "", "", finding.CodeUsage, `a subgroup is named for whatever its records share, so "group" needs --title and --description`},
		{"decisions/api/nonsense", "", "", finding.CodeUsage, `"nonsense" is not in the catalogue`},
		{"decisions/api/data/x/y", "t", "d", "", ""},
		{"specs/flow/missing/deeper", "t", "d", "", ""},
	}
	for _, c := range cases {
		t.Run(c.raw, func(t *testing.T) {
			repo := fixtureStore(t)
			before := snapshot(t, repo)
			_, err := AddLevel(repo, c.raw, c.title, c.description)
			if err == nil {
				t.Fatalf("%s was created", c.raw)
			}
			if c.code != "" {
				assertFinding(t, err, c.code, c.want)
			}
			assertUnchanged(t, before, snapshot(t, repo))
		})
	}
}
