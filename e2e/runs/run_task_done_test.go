package runs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/franwerner/open-record/e2e/harness"
)

// readTaskExecution reads one task's own execution file directly off
// disk — runs/<id>/tasks/<task-id>.json — for tests that need to assert
// on its state (or started/done) without going through a command.
func readTaskExecution(t *testing.T, repo, runID, taskID string) taskExecutionJSON {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, ".openrecord", "runs", runID, "tasks", taskID+".json"))
	if err != nil {
		t.Fatalf("reading %s's execution: %v", taskID, err)
	}
	return harness.Decode[taskExecutionJSON](t, string(raw))
}

// taskExecutionExists reports whether a task has an execution file at
// all — a task with none yet is the normal, implicit `pending` state.
func taskExecutionExists(repo, runID, taskID string) bool {
	_, err := os.Stat(filepath.Join(repo, ".openrecord", "runs", runID, "tasks", taskID+".json"))
	return err == nil
}

// touchedFile reports whether path is in files' modified or created
// list — never deleted, which is reported but never fed to a check's
// `{files}` either.
func touchedFile(files *harness.TaskExecutionFilesJSON, path string) bool {
	if files == nil {
		return false
	}
	return harness.Contains(files.Modified, path) || harness.Contains(files.Created, path)
}

// --- 7: `run task done` — infers `{files}` from a snapshot taken at
//        `run task start` rather than taking it as a flag: a file edited
//        during the task is picked up, a file already dirty before start
//        and never touched again is excluded, one dirty before start and
//        edited again during it is included, no changes at all skips
//        `{files}` checks (others still run), and a stray `--files` is a
//        usage error. All pass -> done; one fails -> unchanged, exit 1; a
//        task with no checks passes. ---

func TestRunTaskDone(t *testing.T) {
	repo := harness.ExecFixture(t)

	t.Run("a task with no checks and no files passes", func(t *testing.T) {
		start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
		id := start.Run.ID
		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "no-op", "title": "Nothing to check", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "rest", "title": "Rest", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
		})
		harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
		harness.MustRun(t, repo, "run", "task", "start", id, "no-op")
		out := harness.Decode[harness.TaskActionOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "no-op"))
		if out.Task.State != "done" {
			t.Errorf("task.state = %q, want done", out.Task.State)
		}
	})

	t.Run("a record check and a per-change check both run, and a failure leaves the task unchanged", func(t *testing.T) {
		// Declared before the run starts: a run's worktree carries the
		// store as it stood at run start, and a task never changes the
		// checks that judge it (issue 19).
		harness.MustRun(t, repo, "check", "add", "record-check",
			"--command", "true",
			"--justified-by", "decisions/api/structure/decision-a.md",
			"--enforces", "decisions/api/structure/decision-a.md")
		// Fails until fixed.txt exists: a task fixes what its check
		// reports, never the check itself.
		harness.MustRun(t, repo, "check", "add", "failing-check",
			"--command", "touch failing-ran.txt && test -f fixed.txt",
			"--justified-by", "decisions/api/structure/decision-a.md",
			"--enforces", "decisions/api/structure/decision-a.md")

		start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
		id, wt := start.Run.ID, start.Run.Worktree

		input := harness.TaskListJSON(t, []map[string]any{
			{"id": "checked", "title": "Checked", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			{"id": "rest", "title": "Rest", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
		})
		harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
		harness.MustRun(t, repo, "run", "task", "start", id, "checked")

		code, stdout, stderr := harness.Run(t, repo, "run", "task", "done", id, "checked")
		if code == harness.ExitOK {
			t.Fatalf("run task done with a failing check exited 0: %s %s", stdout, stderr)
		}
		if _, err := os.Stat(filepath.Join(wt, "failing-ran.txt")); err != nil {
			t.Errorf("failing-check did not run in the run's worktree: %v", err)
		}

		if execution := readTaskExecution(t, repo, id, "checked"); execution.State != "in_progress" {
			t.Errorf("checked's execution state = %q after a failed check, want in_progress (unchanged)", execution.State)
		}

		if err := os.WriteFile(filepath.Join(wt, "fixed.txt"), []byte("fixed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out := harness.Decode[harness.TaskActionOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "checked"))
		if out.Task.State != "done" {
			t.Errorf("task.state = %q once the failing check's cause is fixed, want done", out.Task.State)
		}
	})

	t.Run("files are inferred from a snapshot, never given by the caller", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(repo, "scripts"), 0o755); err != nil {
			t.Fatal(err)
		}
		script := "#!/bin/sh\n" +
			"status=0\n" +
			"for file in \"$@\"; do\n" +
			"  if grep -q BAD-MARKER \"$file\"; then\n" +
			"    echo \"$file contains BAD-MARKER\" >&2\n" +
			"    status=1\n" +
			"  fi\n" +
			"done\n" +
			"exit $status\n"
		if err := os.WriteFile(filepath.Join(repo, "scripts", "no-bad.sh"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}

		harness.MustRun(t, repo, "check", "add", "full-check",
			"--command", "true",
			"--justified-by", "decisions/api/structure/decision-a.md",
			"--enforces", "decisions/api/structure/decision-a.md")
		harness.MustRun(t, repo, "check", "add", "files-check",
			"--command", "scripts/no-bad.sh {files}",
			"--justified-by", "decisions/api/structure/decision-b.md",
			"--enforces", "decisions/api/structure/decision-b.md")
		// failing-check, from the subtest above, is still declared and
		// selected for these files; it passes once fixed.txt exists.
		if err := os.WriteFile(filepath.Join(repo, "fixed.txt"), []byte("fixed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// Committed: a run's worktree branches from HEAD, so the script a
		// check runs, and fixed.txt, have to be there.
		harness.GitCommitAll(t, repo, "files-check fixtures")

		const relPath = "src/api/handlers/upload.go"
		const cleanContent = "package handlers\n\nfunc Upload() {}\n"
		const badContent = "package handlers\n\n// BAD-MARKER\nfunc Upload() {}\n"
		// Every edit a task makes lands in its run's worktree.
		writeTarget := func(wt, content string) {
			// git versions no empty directory, so a fresh worktree may lack it.
			if err := os.MkdirAll(filepath.Join(wt, "src", "api", "handlers"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(wt, filepath.FromSlash(relPath)), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		newTaskForB := func(t *testing.T, taskID string) (string, string) {
			start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
			id := start.Run.ID
			input := harness.TaskListJSON(t, []map[string]any{
				{"id": taskID, "title": "B", "records": []string{"decisions/api/structure/decision-b.md"}, "depends_on": []string{}},
				{"id": "other", "title": "A", "records": []string{"decisions/api/structure/decision-a.md"}, "depends_on": []string{}},
			})
			harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
			return id, start.Run.Worktree
		}

		resultFor := func(results []runTaskDoneCheckJSON, id string) (runTaskDoneCheckJSON, bool) {
			for _, result := range results {
				if result.ID == id {
					return result, true
				}
			}
			return runTaskDoneCheckJSON{}, false
		}

		t.Run("a file edited after start is picked up and its check runs on it", func(t *testing.T) {
			id, wt := newTaskForB(t, "picked-up")
			harness.MustRun(t, repo, "run", "task", "start", id, "picked-up")
			writeTarget(wt, cleanContent)

			out := harness.Decode[runTaskDoneOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "picked-up"))
			if out.Task.State != "done" {
				t.Fatalf("task.state = %q, want done", out.Task.State)
			}
			result, ok := resultFor(out.Checks, "files-check")
			if !ok || result.Result != "passed" {
				t.Errorf("files-check = %+v, want it to have run and passed", result)
			}
			if !touchedFile(out.Task.Files, relPath) {
				t.Errorf("task.files = %+v, want it to include %s (as created)", out.Task.Files, relPath)
			}
			if out.Task.Files == nil || !harness.Contains(out.Task.Files.Created, relPath) {
				t.Errorf("task.files.created = %+v, want it to name %s — it was never in the snapshot", out.Task.Files, relPath)
			}
		})

		t.Run("a file already dirty before start, untouched during the task, is excluded", func(t *testing.T) {
			id, wt := newTaskForB(t, "pre-dirty")
			writeTarget(wt, badContent) // dirty BEFORE start, with content a run would fail on
			harness.MustRun(t, repo, "run", "task", "start", id, "pre-dirty")
			// never touched again between start and done

			out := harness.Decode[runTaskDoneOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "pre-dirty"))
			if out.Task.State != "done" {
				t.Fatalf("task.state = %q, want done (files-check must never run against BAD-MARKER)", out.Task.State)
			}
			// Nothing changed, so files-check runs over the tracked files
			// the task's record governs (task 22): never the stray dirty
			// file the task never touched.
			result, ok := resultFor(out.Checks, "files-check")
			if !ok || result.Result != "passed" || strings.Contains(result.Command, relPath) {
				t.Errorf("files-check = %+v, want it run over the record's tracked files, without %s", result, relPath)
			}
			if touchedFile(out.Task.Files, relPath) {
				t.Errorf("task.files = %+v, must not include %s: it was never touched during the task", out.Task.Files, relPath)
			}
			if out.Task.Files == nil || len(out.Task.Files.Deleted) != 0 {
				t.Errorf("task.files.deleted = %+v, want empty: the file still exists", out.Task.Files)
			}
		})

		t.Run("a file dirty before start AND edited during the task is included", func(t *testing.T) {
			id, wt := newTaskForB(t, "pre-dirty-and-edited")
			writeTarget(wt, badContent)
			harness.MustRun(t, repo, "run", "task", "start", id, "pre-dirty-and-edited")
			writeTarget(wt, cleanContent) // edited during the task: the marker is gone

			out := harness.Decode[runTaskDoneOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "pre-dirty-and-edited"))
			if out.Task.State != "done" {
				t.Fatalf("task.state = %q, want done", out.Task.State)
			}
			result, ok := resultFor(out.Checks, "files-check")
			if !ok || result.Result != "passed" {
				t.Errorf("files-check = %+v, want it to have run against the now-clean content and passed", result)
			}
			if !touchedFile(out.Task.Files, relPath) {
				t.Errorf("task.files = %+v, want it to include %s (as modified)", out.Task.Files, relPath)
			}
			if out.Task.Files == nil || !harness.Contains(out.Task.Files.Modified, relPath) {
				t.Errorf("task.files.modified = %+v, want it to name %s — it was already in the snapshot", out.Task.Files, relPath)
			}
		})

		t.Run("no files changed: {files} checks run over the records' files, others still run, task is done", func(t *testing.T) {
			start := harness.Decode[harness.RunStartOutput](t, harness.MustRun(t, repo, "run", "start", "--scope", "decisions/api/structure"))
			id := start.Run.ID
			input := harness.TaskListJSON(t, []map[string]any{
				{"id": "no-changes", "title": "Both", "records": []string{
					"decisions/api/structure/decision-a.md", "decisions/api/structure/decision-b.md",
				}, "depends_on": []string{}},
			})
			harness.MustRun(t, repo, "run", "tasks", "set", id, "--file", harness.WriteFile(t, input))
			harness.MustRun(t, repo, "run", "task", "start", id, "no-changes")
			// nothing edited at all between start and done

			out := harness.Decode[runTaskDoneOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "no-changes"))
			if out.Task.State != "done" {
				t.Fatalf("task.state = %q, want done", out.Task.State)
			}
			// Task 22: a task that changed nothing verifies its records
			// against the code they govern, so files-check runs over it.
			filesCheck, ok := resultFor(out.Checks, "files-check")
			if !ok || filesCheck.Result != "passed" || !strings.Contains(filesCheck.Command, "src/api/") {
				t.Errorf("files-check = %+v, want it run and passed over the records' files under src/api/", filesCheck)
			}
			fullCheck, ok := resultFor(out.Checks, "full-check")
			if !ok || fullCheck.Result != "passed" {
				t.Errorf("full-check = %+v, want it to have still run and passed", fullCheck)
			}
			if out.Task.Files == nil ||
				len(out.Task.Files.Modified) != 0 || len(out.Task.Files.Created) != 0 || len(out.Task.Files.Deleted) != 0 {
				t.Errorf("task.files = %+v, want all three lists empty", out.Task.Files)
			}
		})

		t.Run("--files is a usage error", func(t *testing.T) {
			id, _ := newTaskForB(t, "stray-flag")
			harness.MustRun(t, repo, "run", "task", "start", id, "stray-flag")

			code, stdout, stderr := harness.Run(t, repo, "run", "task", "done", id, "stray-flag", "--files", relPath)
			if code == harness.ExitOK {
				t.Fatalf("run task done --files exited 0, want a usage error: %s", stdout)
			}
			got := harness.Decode[harness.Finding](t, stderr)
			if got.Code != "usage" {
				t.Errorf("code = %q, want usage: %s %s", got.Code, stdout, stderr)
			}
		})

		t.Run("a file deleted during the task is reported but never passed to checks", func(t *testing.T) {
			// Committed first, so it is tracked at HEAD and clean (not in
			// any snapshot) right up until it is deleted during the task
			// — the one case neither "in the snapshot" nor "untracked and
			// new" covers on its own.
			legacyRelPath := "src/api/handlers/legacy.go"
			if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(legacyRelPath)), []byte("package handlers\n\nfunc Legacy() {}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			harness.GitCommitAll(t, repo, "add legacy.go for the deleted-file test")

			id, wt := newTaskForB(t, "delete-legacy")
			harness.MustRun(t, repo, "run", "task", "start", id, "delete-legacy")
			if err := os.Remove(filepath.Join(wt, filepath.FromSlash(legacyRelPath))); err != nil {
				t.Fatal(err)
			}

			out := harness.Decode[runTaskDoneOutput](t, harness.MustRun(t, repo, "run", "task", "done", id, "delete-legacy"))
			if out.Task.State != "done" {
				t.Fatalf("task.state = %q, want done", out.Task.State)
			}
			if out.Task.Files == nil || !harness.Contains(out.Task.Files.Deleted, legacyRelPath) {
				t.Errorf("task.files.deleted = %+v, want it to name %s", out.Task.Files, legacyRelPath)
			}
			if touchedFile(out.Task.Files, legacyRelPath) {
				t.Errorf("task.files = %+v, must not report %s as modified or created", out.Task.Files, legacyRelPath)
			}
			// Deleted files are never fed to a check's {files}: with
			// nothing modified or created, files-check has nothing to
			// run against and is skipped, never run with legacy.go.
			filesCheck, ok := resultFor(out.Checks, "files-check")
			if !ok || filesCheck.Result != "skipped" {
				t.Errorf("files-check = %+v, want skipped: a deleted file is never passed to {files}", filesCheck)
			}
		})
	})
}
