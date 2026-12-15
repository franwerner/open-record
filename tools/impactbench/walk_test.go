package main

import (
	"reflect"
	"testing"
)

func TestWalkTask_followsRelationsOnlyFromWhatTheReviewKeeps(t *testing.T) {
	neighbours := relationGraph(map[string]record{
		"a.md": {Path: "a.md", Links: []string{"b.md"}},
		"b.md": {Path: "b.md", Links: []string{"c.md"}},
		"c.md": {Path: "c.md"},
		"x.md": {Path: "x.md", Links: []string{"y.md"}},
		"y.md": {Path: "y.md"},
		"z.md": {Path: "z.md"},
	})
	tk := task{Governs: []string{"a.md", "c.md", "z.md"}, Also: []string{"b.md"}}

	got := walkTask(tk, []string{"a.md", "x.md", "a.md"}, neighbours, 2)

	want := walkGrade{
		Governs: 3, Also: 1,
		Reviewed:     []int{2, 1, 1},
		GovernsFound: []int{1, 0, 1},
		AlsoFound:    []int{0, 1, 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("walkTask = %+v, want %+v", got, want)
	}
}

func TestWalkTask_stopsAtTheHopLimit(t *testing.T) {
	neighbours := relationGraph(map[string]record{
		"a.md": {Path: "a.md", Links: []string{"b.md"}},
		"b.md": {Path: "b.md", Links: []string{"c.md"}},
		"c.md": {Path: "c.md"},
	})
	tk := task{Governs: []string{"a.md", "b.md", "c.md"}}

	got := walkTask(tk, []string{"a.md"}, neighbours, 1)

	if !reflect.DeepEqual(got.Reviewed, []int{1, 1}) || !reflect.DeepEqual(got.GovernsFound, []int{1, 1}) {
		t.Fatalf("walkTask = %+v, want two hops reviewing and finding one record each", got)
	}
}

func TestRelationGraph_linksBothWaysWithoutAnchorsOrUnknownRecords(t *testing.T) {
	got := relationGraph(map[string]record{
		"q.md": {Path: "q.md", Links: []string{"f.md#a-scenario", "missing.md"}},
		"f.md": {Path: "f.md"},
	})

	want := map[string][]string{"q.md": {"f.md"}, "f.md": {"q.md"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("relationGraph = %v, want %v", got, want)
	}
}
