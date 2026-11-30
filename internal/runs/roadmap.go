package runs

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/franwerner/open-record/internal/check"
	"github.com/franwerner/open-record/internal/finding"
	"github.com/franwerner/open-record/internal/store"
)

// Task 21: `run roadmap` — what is left to implement, in waves ordered only
// by the relations the store already declares, and the one function a bare
// `run start` takes its next wave from. See docs/reference/cli-run.md#run-roadmap.

// Kinds a roadmap blocked_by entry carries on top of compliance's own
// (pending, contradicts, missing, copied verbatim from a blocked event):
// blockedByDepends names a record that is itself blocked, the one this
// record waits on.
const blockedByDepends = "depends"

// RoadmapEntry is one record placed in a wave.
type RoadmapEntry struct {
	Path string `json:"path"`
	// Run is the id of a run whose plan already holds this record: open, or
	// closed with its merge still awaiting (task 22).
	Run string `json:"run,omitempty"`
}

// RoadmapBlocked is one record that cannot be placed yet, and what blocks it.
type RoadmapBlocked struct {
	Path      string                  `json:"path"`
	BlockedBy []store.ComplianceBlock `json:"blocked_by"`
}

// RoadmapResult is `run roadmap`'s whole report.
type RoadmapResult struct {
	Waves   [][]RoadmapEntry `json:"waves"`
	Blocked []RoadmapBlocked `json:"blocked"`
}

// roadmapNode is one decision or spec, with what the roadmap needs to place
// it: whether it is work at all, and what has to come before it.
type roadmapNode struct {
	status store.Status
	state  string
	// ownBlocks is the blocked-by list of the compliance event that made
	// this record blocked; empty unless state is blocked.
	ownBlocks []store.ComplianceBlock
	// before is every record that has to be implemented before this one:
	// the decisions it depends on, the decisions serving it (a spec), and
	// the functional specs it qualifies (a quality spec).
	before []string
}

// computeRoadmap places every decision and spec in repo's store. It reads
// the store as it stands and never validates it: every caller has already
// run check.Store, so every relation here resolves. Open runs are read from
// main, where runs/ lives (issue 20).
func computeRoadmap(d Deps, repo, main string) (RoadmapResult, error) {
	nodes, err := roadmapNodes(repo)
	if err != nil {
		return RoadmapResult{}, err
	}
	inRun, err := recordsInHeldRuns(d, repo, main)
	if err != nil {
		return RoadmapResult{}, err
	}

	paths := make([]string, 0, len(nodes))
	for recordPath := range nodes {
		paths = append(paths, recordPath)
	}
	sort.Strings(paths)

	// blocks and waves are memoized over the acyclic "before" graph: the
	// store's own validation rejects a depends-on cycle, and serves and
	// qualifies only ever point from decisions to specs and from quality
	// specs to functional ones, so no cycle can form across them.
	blocks := map[string][]store.ComplianceBlock{}
	blocksDone := map[string]bool{}
	var blocksOf func(string) []store.ComplianceBlock
	blocksOf = func(recordPath string) []store.ComplianceBlock {
		if blocksDone[recordPath] {
			return blocks[recordPath]
		}
		blocksDone[recordPath] = true
		node := nodes[recordPath]
		if node.state == store.StateBlocked {
			blocks[recordPath] = node.ownBlocks
			return node.ownBlocks
		}
		var result []store.ComplianceBlock
		for _, before := range node.before {
			prior, ok := nodes[before]
			if !ok {
				continue
			}
			switch {
			case prior.status == store.Pending:
				result = append(result, store.ComplianceBlock{Kind: store.BlockedByPending, Record: before})
			case roadmapIsWork(prior) && len(blocksOf(before)) > 0:
				result = append(result, store.ComplianceBlock{Kind: blockedByDepends, Record: before})
			}
		}
		blocks[recordPath] = result
		return result
	}

	waveOf := map[string]int{}
	var placeWave func(string) int
	placeWave = func(recordPath string) int {
		if wave, ok := waveOf[recordPath]; ok {
			return wave
		}
		wave := 0
		for _, before := range nodes[recordPath].before {
			if prior, ok := nodes[before]; ok && roadmapIsWork(prior) {
				if next := placeWave(before) + 1; next > wave {
					wave = next
				}
			}
		}
		waveOf[recordPath] = wave
		return wave
	}

	result := RoadmapResult{Waves: [][]RoadmapEntry{}, Blocked: []RoadmapBlocked{}}
	for _, recordPath := range paths {
		node := nodes[recordPath]
		if !roadmapIsWork(node) {
			continue
		}
		if blocked := blocksOf(recordPath); len(blocked) > 0 {
			result.Blocked = append(result.Blocked, RoadmapBlocked{Path: recordPath, BlockedBy: blocked})
			continue
		}
		wave := placeWave(recordPath)
		for len(result.Waves) <= wave {
			result.Waves = append(result.Waves, []RoadmapEntry{})
		}
		result.Waves[wave] = append(result.Waves[wave], RoadmapEntry{Path: recordPath, Run: inRun[recordPath]})
	}
	return result, nil
}

// roadmapIsWork reports whether a record is something left to implement:
// accepted, and unknown, outdated or blocked in compliance. An up_to_date
// record is done; a pending one settles nothing yet.
func roadmapIsWork(node roadmapNode) bool {
	return node.status == store.Accepted && node.state != store.StateUpToDate
}

// roadmapNodes reads every decision and spec once, with its compliance state
// and the records it has to come after.
func roadmapNodes(repo string) (map[string]roadmapNode, error) {
	files, _, err := store.Walk(repo, store.Coordinate{})
	if err != nil {
		return nil, err
	}
	nodes := map[string]roadmapNode{}
	served := map[string][]string{}
	for _, file := range files {
		if file.IsIndex {
			continue
		}
		coordinate, parseErr := store.ParseCoordinate(path.Dir(file.Path))
		if parseErr != nil {
			continue
		}
		full := filepath.Join(repo, store.Root, filepath.FromSlash(file.Path))
		record, readFindings := store.ReadRecord(full, coordinate.Kind)
		if finding.HasError(readFindings) {
			// check.Store already ran clean; reaching this means the file
			// changed on disk between the two reads.
			return nil, readFindings[0]
		}

		node := roadmapNode{status: record.Status, state: store.StateUnknown}
		compliance, loadErr := store.LoadCompliance(repo, file.Path)
		switch {
		case loadErr == nil:
			node.state = store.ComplianceState(compliance.Events, record.BodyHash)
			if node.state == store.StateBlocked {
				last, _ := compliance.Last()
				node.ownBlocks = last.BlockedBy
			}
		case !store.IsComplianceUndeclared(loadErr):
			return nil, loadErr
		}

		for _, ref := range record.DependsOn {
			if target, ok := check.ResolveRecordRef(ref); ok {
				node.before = append(node.before, target)
			}
		}
		for _, ref := range record.Serves {
			if target, ok := check.ResolveRecordRef(ref); ok {
				served[target] = append(served[target], file.Path)
			}
		}
		for _, ref := range record.Qualifies {
			target, _, _ := strings.Cut(ref, "#")
			if resolved, ok := check.ResolveRecordRef(target); ok {
				node.before = append(node.before, resolved)
			}
		}
		nodes[file.Path] = node
	}
	for spec, decisions := range served {
		if node, ok := nodes[spec]; ok {
			node.before = append(node.before, decisions...)
			nodes[spec] = node
		}
	}
	return nodes, nil
}

// recordsInHeldRuns maps every record a run still holds — open, or
// awaiting merge into repo's HEAD (task 22) — to that run's id, the
// earliest by id when two hold the same record.
func recordsInHeldRuns(d Deps, repo, main string) (map[string]string, error) {
	ids, err := store.RunIDs(main)
	if err != nil {
		return nil, err
	}
	sort.Strings(ids)
	held := map[string]string{}
	for _, id := range ids {
		run, err := store.LoadRun(main, id)
		if err != nil {
			return nil, err
		}
		if !runHoldsRecords(d, repo, run) {
			continue
		}
		plan, err := store.LoadPlan(main, id)
		if err != nil {
			return nil, err
		}
		for _, record := range plan.Records {
			if _, taken := held[record.Path]; !taken {
				held[record.Path] = id
			}
		}
	}
	return held, nil
}

// Roadmap is `run roadmap`: the store validated whole — an order built on a
// store with an error anywhere is not trustworthy — then every decision and
// spec left to implement, in waves, and the ones blocked.
func Roadmap(d Deps, repo, main string) (RoadmapResult, error) {
	findings, err := check.Store(repo, store.Coordinate{}, d.Git)
	if err != nil {
		return RoadmapResult{}, err
	}
	if finding.HasError(findings) {
		return RoadmapResult{}, Refusal{Report: map[string]any{"findings": findings}}
	}
	result, err := computeRoadmap(d, repo, main)
	if err != nil {
		return RoadmapResult{}, fmt.Errorf("run roadmap: %w", err)
	}
	return result, nil
}
