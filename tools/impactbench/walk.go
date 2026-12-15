package main

import (
	"fmt"
	"sort"
	"strings"
)

// walkHops is how many times the walk follows declared relations past the
// records it starts from.
const walkHops = 2

// walkGrade is what a walk over the store's relations would hand one task's
// review, hop by hop. Hop 0 is everything impact names for the task's files,
// unranked, plus what the search served; each later hop is the declared
// neighbours (serves, depends-on, qualifies, both ways) of the records the
// review kept in the hop before, not reviewed yet. The task's labels stand in
// for the review: it keeps a record the task's governs or also lists.
type walkGrade struct {
	Governs      int   `json:"governs"`
	Also         int   `json:"also"`
	Reviewed     []int `json:"reviewed"`
	GovernsFound []int `json:"governs_found"`
	AlsoFound    []int `json:"also_found"`
}

// relationGraph links every record to the records its serves, depends-on and
// qualifies name, in both directions, anchors dropped and records the store
// does not hold ignored.
func relationGraph(records map[string]record) map[string][]string {
	linked := map[string]map[string]bool{}
	link := func(from, to string) {
		if linked[from] == nil {
			linked[from] = map[string]bool{}
		}
		linked[from][to] = true
	}
	for path, r := range records {
		for _, target := range r.Links {
			target, _, _ = strings.Cut(target, "#")
			if _, ok := records[target]; !ok || target == path {
				continue
			}
			link(path, target)
			link(target, path)
		}
	}
	graph := make(map[string][]string, len(linked))
	for path, targets := range linked {
		for target := range targets {
			graph[path] = append(graph[path], target)
		}
		sort.Strings(graph[path])
	}
	return graph
}

// walkTask walks from start for up to hops hops, expanding only from the
// records the review keeps.
func walkTask(t task, start []string, neighbours map[string][]string, hops int) walkGrade {
	governs, also := set(t.Governs), set(t.Also)
	g := walkGrade{Governs: len(governs), Also: len(also)}
	reviewed := map[string]bool{}
	frontier := unique(start)
	for hop := 0; hop <= hops; hop++ {
		var next []string
		queued := map[string]bool{}
		found, foundAlso := 0, 0
		for _, path := range frontier {
			reviewed[path] = true
		}
		for _, path := range frontier {
			switch {
			case governs[path]:
				found++
			case also[path]:
				foundAlso++
			default:
				continue
			}
			for _, neighbour := range neighbours[path] {
				if !reviewed[neighbour] && !queued[neighbour] {
					queued[neighbour] = true
					next = append(next, neighbour)
				}
			}
		}
		g.Reviewed = append(g.Reviewed, len(frontier))
		g.GovernsFound = append(g.GovernsFound, found)
		g.AlsoFound = append(g.AlsoFound, foundAlso)
		sort.Strings(next)
		frontier = next
	}
	return g
}

// unique is paths without repeats, in order of first appearance.
func unique(paths []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, path := range paths {
		if !seen[path] {
			seen[path] = true
			out = append(out, path)
		}
	}
	return out
}

// renderWalk is the walk's pooled numbers, cumulative by hop: how many records
// the review got per task, and how much of every task's governs and also it
// had found by then.
func renderWalk(results []taskResult) string {
	if len(results) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Walk\n\nWhat a walk would hand the review: hop 0 is every record impact names, unranked, " +
		"plus what the search served; each hop after follows serves, depends-on and qualifies from what the " +
		"review kept (the labels stand in for it). Cumulative.\n\n")
	b.WriteString("| Hop | Reviewed per task | Governs found | Also found |\n| --- | --- | --- | --- |\n")
	var governs, also, reviewed, found, foundAlso int
	for _, r := range results {
		governs += r.Walk.Governs
		also += r.Walk.Also
	}
	for hop := 0; hop <= walkHops; hop++ {
		for _, r := range results {
			if hop < len(r.Walk.Reviewed) {
				reviewed += r.Walk.Reviewed[hop]
				found += r.Walk.GovernsFound[hop]
				foundAlso += r.Walk.AlsoFound[hop]
			}
		}
		fmt.Fprintf(&b, "| %d | %.1f | %s (%d of %d) | %s (%d of %d) |\n", hop,
			float64(reviewed)/float64(len(results)), shareOf(share(found, governs), governs), found, governs,
			shareOf(share(foundAlso, also), also), foundAlso, also)
	}
	return b.String()
}
