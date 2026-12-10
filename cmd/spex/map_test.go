package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dmitriyb/spexmachina/lifecycle"
	"github.com/dmitriyb/spexmachina/mapping"
	"github.com/dmitriyb/spexmachina/merkle"
)

// writeTestJournal writes the journal at dir's resolved .spex/ location
// with the given raw lines, one per line.
func writeTestJournal(t *testing.T, dir string, lines []string) {
	t.Helper()
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\n") + "\n"
	}
	stateDir := projectStateDir(dir)
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", stateDir, err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, lifecycle.JournalFileName), []byte(content), 0644); err != nil {
		t.Fatalf("write journal: %v", err)
	}
}

// seedMapSnapshot writes an empty-tree snapshot at dir's resolved .spex/
// location, marking dir's project as initialised for the lifecycle
// pre-flight map.go's commands run — same as cmd/spex/diff.go's own tests
// seed before exercising a command that expects to run past the
// uninitialised-project refusal. It seeds the snapshot alone, deliberately:
// TestFR_MapList_NoJournal relies on a project whose snapshot exists but
// whose journal does not, to exercise the broken-project branch.
func seedMapSnapshot(t *testing.T, dir string) {
	t.Helper()
	stateDir := projectStateDir(dir)
	if err := merkle.Save(merkle.EmptyTree(), filepath.Join(stateDir, lifecycle.SnapshotFileName), time.Now()); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
}

func TestFR_MapGet_ByIdentityHash(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"a1b2c3d4e5f6","name":"ActionClassifier","node_type":"component","module":"impact","before":null,"after":"h1","git_head":"cafe1234","proposal":"prop1"}`,
		`{"event":"task_created","for":"e1","task_id":"spexmachina-abc"}`,
	})

	out, err := runSpex(t, "map", "get", "--spec-dir", dir, "a1b2c3d4e5f6")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if got["node"] != "a1b2c3d4e5f6" {
		t.Errorf("want node a1b2c3d4e5f6, got %v", got["node"])
	}
	if got["task_id"] != "spexmachina-abc" {
		t.Errorf("want task_id spexmachina-abc, got %v", got["task_id"])
	}
	if got["name"] != "ActionClassifier" {
		t.Errorf("want name ActionClassifier, got %v", got["name"])
	}
}

func TestFR_MapGet_ByTaskID(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"a1b2c3d4e5f6","name":"ActionClassifier","node_type":"component","module":"impact","before":null,"after":"h1","git_head":"cafe1234","proposal":"prop1"}`,
		`{"event":"task_created","for":"e1","task_id":"spexmachina-abc"}`,
	})

	byHash, err := runSpex(t, "map", "get", "--spec-dir", dir, "a1b2c3d4e5f6")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	byTask, err := runSpex(t, "map", "get", "--spec-dir", dir, "spexmachina-abc")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if byHash != byTask {
		t.Fatalf("hash and task-id lookups should be identical: %q vs %q", byHash, byTask)
	}
}

func TestFR_MapGet_UnknownKey(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, nil)

	_, err := runSpex(t, "map", "get", "--spec-dir", dir, "deadbeefdead")
	if err == nil {
		t.Fatal("want error for unknown key, got nil")
	}
}

func TestFR_MapGet_IntegerKeyGone(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"a1b2c3d4e5f6","name":"ActionClassifier","node_type":"component","module":"impact","before":null,"after":"h1","git_head":"cafe1234","proposal":"prop1"}`,
		`{"event":"task_created","for":"e1","task_id":"spexmachina-abc"}`,
	})

	// "1" is not 12-hex-shaped, so it is tried as a task id — and none
	// exists — rather than falling back to any integer record-id parse.
	_, err := runSpex(t, "map", "get", "--spec-dir", dir, "1")
	if err == nil {
		t.Fatal("want error for integer-shaped key, got nil")
	}
}

func TestFR_MapList_FoldedLinkage(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"a1b2c3d4e5f6","name":"Comp1","node_type":"component","module":"m","before":null,"after":"h1","git_head":"g1","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"task-1"}`,
		`{"event":"removed","eid":"e2","node":"dddddddddddd","name":"CompY","node_type":"component","module":"modD","before":"h1","after":null,"git_head":"g2","proposal":"remove-prop"}`,
		`{"event":"task_closed","for":"e2","task_id":"task-Y"}`,
		`{"event":"task_created","for":"e2","task_id":"br-cleanup"}`,
		`{"event":"registered","eid":"e9","proposal":"2026-08-11-slug","git_head":"g9"}`,
		`{"event":"task_created","for":"e9","task_id":"epic-1"}`,
		`{"event":"task_created","proposal":"legacy-slug","task_id":"epic-legacy"}`,
	})

	out, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	var entries []map[string]any
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("output should be valid JSON array: %v\noutput: %s", err, out)
	}
	if len(entries) != 4 {
		t.Fatalf("want 4 entries, got %d: %s", len(entries), out)
	}

	var removed, registeredEpic, legacyEpic map[string]any
	for _, e := range entries {
		switch {
		case e["node"] == "dddddddddddd":
			removed = e
		case e["proposal"] == "2026-08-11-slug":
			registeredEpic = e
		case e["proposal"] == "legacy-slug":
			legacyEpic = e
		}
	}
	if removed == nil {
		t.Fatalf("want an entry for the removed node, got %s", out)
	}
	if removed["removed"] != true {
		t.Errorf("removed node with a cleanup task should still report removed=true, got %v", removed["removed"])
	}
	if removed["task_id"] != "br-cleanup" {
		t.Errorf("removed node should adopt the cleanup task id, got %v", removed["task_id"])
	}

	if registeredEpic == nil {
		t.Fatalf("want an entry for the registered-sourced epic, got %s", out)
	}
	if registeredEpic["task_id"] != "epic-1" {
		t.Errorf("registered epic task_id: want epic-1, got %v", registeredEpic["task_id"])
	}
	if registeredEpic["git_head"] != "g9" {
		t.Errorf("registered epic git_head: want g9, got %v", registeredEpic["git_head"])
	}
	if _, hasNode := registeredEpic["node"]; hasNode {
		t.Errorf("registered epic should carry no node field, got %v", registeredEpic["node"])
	}

	if legacyEpic == nil {
		t.Fatalf("want an entry for the legacy slug-keyed epic, got %s", out)
	}
	if legacyEpic["task_id"] != "epic-legacy" {
		t.Errorf("legacy epic task_id: want epic-legacy, got %v", legacyEpic["task_id"])
	}
	if _, hasNode := legacyEpic["node"]; hasNode {
		t.Errorf("legacy epic should carry no node field, got %v", legacyEpic["node"])
	}

	// Both epic entries must also surface individually through `map get`,
	// by their task id, with the same shape `map list` folded them into.
	registeredGet, err := runSpex(t, "map", "get", "--spec-dir", dir, "epic-1")
	if err != nil {
		t.Fatalf("map get epic-1: want no error, got %v", err)
	}
	var registeredGot map[string]any
	if err := json.Unmarshal([]byte(registeredGet), &registeredGot); err != nil {
		t.Fatalf("map get epic-1: output should be valid JSON: %v\noutput: %s", err, registeredGet)
	}
	if registeredGot["proposal"] != "2026-08-11-slug" || registeredGot["git_head"] != "g9" || registeredGot["task_id"] != "epic-1" {
		t.Errorf("map get epic-1: want the registered-sourced epic entry, got %+v", registeredGot)
	}
	if _, hasNode := registeredGot["node"]; hasNode {
		t.Errorf("map get epic-1: should carry no node field, got %v", registeredGot["node"])
	}

	legacyGet, err := runSpex(t, "map", "get", "--spec-dir", dir, "epic-legacy")
	if err != nil {
		t.Fatalf("map get epic-legacy: want no error, got %v", err)
	}
	var legacyGot map[string]any
	if err := json.Unmarshal([]byte(legacyGet), &legacyGot); err != nil {
		t.Fatalf("map get epic-legacy: output should be valid JSON: %v\noutput: %s", err, legacyGet)
	}
	if legacyGot["proposal"] != "legacy-slug" || legacyGot["task_id"] != "epic-legacy" {
		t.Errorf("map get epic-legacy: want the legacy slug-keyed epic entry, got %+v", legacyGot)
	}
	if _, hasNode := legacyGot["node"]; hasNode {
		t.Errorf("map get epic-legacy: should carry no node field, got %v", legacyGot["node"])
	}
}

// TestFR_MapList_NoProjectState covers test_map_command.md's "No journal
// exists" edge case, the "directory with no project state at all" branch:
// the pre-flight refuses before the store is consulted, naming spex init
// and exiting with the not-a-spex-project code.
func TestFR_MapList_NoProjectState(t *testing.T) {
	dir := t.TempDir()

	_, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error when no project state exists, got nil")
	}
	if exitCodeOf(err) != exitNotAProject {
		t.Fatalf("want exit code %d, got %d (%v)", exitNotAProject, exitCodeOf(err), err)
	}
	if !strings.Contains(err.Error(), "spex init") {
		t.Fatalf("want error naming 'spex init', got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(projectStateDir(dir), lifecycle.JournalFileName)); statErr == nil {
		t.Fatal("map list must not create the journal file")
	}
}

// TestFR_MapList_NoJournal covers the other branch of the same edge case:
// a state directory (a snapshot exists — the interim initialised signal)
// missing its journal is a broken project, not an empty answer. The old
// empty-array response survives only at the MappingStore library layer,
// which this pre-flight now sits in front of.
func TestFR_MapList_NoJournal(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)

	_, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error when the journal is missing, got nil")
	}
	if !strings.Contains(err.Error(), "spex doctor") {
		t.Fatalf("want error naming 'spex doctor', got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(projectStateDir(dir), lifecycle.JournalFileName)); statErr == nil {
		t.Fatal("map list must not create the journal file")
	}
}

func TestFR_MapList_MalformedLine(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"aaaaaaaaaaaa","name":"Foo","node_type":"component","module":"m","before":null,"after":"h1","git_head":"g1","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"t1"}`,
		`not-json`,
	})

	_, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for malformed journal line, got nil")
	}
	if !strings.Contains(err.Error(), "map:") || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("want error naming the file and line, got %v", err)
	}
	if !strings.Contains(err.Error(), "spex doctor") {
		t.Fatalf("want the pre-flight's broken-project error naming 'spex doctor', got %v", err)
	}
	if exitCodeOf(err) != exitNotAProject {
		t.Fatalf("want exit code %d, got %d (%v)", exitNotAProject, exitCodeOf(err), err)
	}
}

// TestFR_MapList_J1_SchemaViolatingLine covers test_schema_loading.md's J1:
// a third journal line that is well-formed JSON but violates the
// journal-line schema — an event outside the declared set — stops `spex map
// list` before the store is read, exiting with the not-a-spex-project code
// and naming both `spex doctor` and the offending line. This is distinct
// from TestFR_MapList_MalformedLine, which covers a line that is not valid
// JSON at all; here the line parses as JSON but fails schema validation.
func TestFR_MapList_J1_SchemaViolatingLine(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"aaaaaaaaaaaa","name":"Foo","node_type":"component","module":"m","before":null,"after":"h1","git_head":"g1","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"t1"}`,
		`{"event":"bogus","eid":"e2"}`,
	})

	out, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for a journal line that violates the journal-line schema, got nil")
	}
	if exitCodeOf(err) != exitNotAProject {
		t.Fatalf("want exit code %d, got %d (%v)", exitNotAProject, exitCodeOf(err), err)
	}
	if !strings.Contains(err.Error(), "spex doctor") {
		t.Fatalf("want error naming 'spex doctor', got %v", err)
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("want error naming the offending line (3), got %v", err)
	}
	if out != "" {
		t.Errorf("want no output document produced, got stdout: %q", out)
	}
}

// TestFR_MapList_J1_DeclaredEventAccepted is the other half of J1: the same
// third line, valid JSON with a declared event, is accepted.
func TestFR_MapList_J1_DeclaredEventAccepted(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"aaaaaaaaaaaa","name":"Foo","node_type":"component","module":"m","before":null,"after":"h1","git_head":"g1","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"t1"}`,
		`{"event":"added","eid":"e2","node":"bbbbbbbbbbbb","name":"Bar","node_type":"component","module":"m","before":null,"after":"h2","git_head":"g2","proposal":"p1"}`,
		`{"event":"task_created","for":"e2","task_id":"t2"}`,
	})

	out, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err != nil {
		t.Fatalf("want no error for a well-formed, schema-valid journal, got %v", err)
	}
	var entries []map[string]any
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("output should be valid JSON array: %v\noutput: %s", err, out)
	}
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d: %s", len(entries), out)
	}
}

// setupMapContextTestSpec creates a spec directory with project.json, one
// module declaring a live component, and a journal pairing that component
// with a task plus recording one removed node's biography.
func setupMapContextTestSpec(t *testing.T) (specDir string) {
	t.Helper()
	dir := t.TempDir()
	seedMapSnapshot(t, dir)

	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"}
		]
	}`)

	alphaDir := filepath.Join(dir, "alpha")
	if err := os.MkdirAll(alphaDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, alphaDir, "module.json", `{
		"name": "alpha",
		"components": [
			{"id": "aabbccddeeff", "name": "Comp1", "content": "arch_comp1.md"},
			{"id": "ffeeddccbbaa", "name": "Comp2", "content": "arch_comp2.md", "uses": ["aabbccddeeff"]}
		],
		"test_sections": [
			{"id": "333333333333", "name": "Comp1 tests", "content": "test_comp1.md", "describes": ["aabbccddeeff"]}
		]
	}`)
	writeTestFile(t, alphaDir, "arch_comp1.md", "# Comp1\n")
	writeTestFile(t, alphaDir, "arch_comp2.md", "# Comp2\n")
	writeTestFile(t, alphaDir, "test_comp1.md", "# Comp1 tests\n")

	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"aabbccddeeff","name":"Comp1","node_type":"component","module":"alpha","before":null,"after":"h1","git_head":"cafe1234","proposal":"prop1"}`,
		`{"event":"task_created","for":"e1","task_id":"test-abc"}`,
		`{"event":"added","eid":"e2","node":"dddddddddddd","name":"Retired","node_type":"component","module":"alpha","before":null,"after":"h2","git_head":"babe0000","proposal":"prop2"}`,
		`{"event":"task_created","for":"e2","task_id":"test-def"}`,
		`{"event":"removed","eid":"e3","node":"dddddddddddd","name":"Retired","node_type":"component","module":"alpha","before":"h2","after":null,"git_head":"cafe5678","proposal":"prop3"}`,
		`{"event":"added","eid":"e4","node":"ffeeddccbbaa","name":"Comp2","node_type":"component","module":"alpha","before":null,"after":"h4","git_head":"feed0001","proposal":"prop4"}`,
	})

	return dir
}

func TestFR_MapContext_LiveNode(t *testing.T) {
	specDir := setupMapContextTestSpec(t)

	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, "aabbccddeeff")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	var result mapping.ContextResult
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if result.Removed {
		t.Fatal("want live result, got Removed=true")
	}
	if result.ArchFile == "" {
		t.Error("want non-empty arch_file")
	}
	if result.ModuleFile == "" {
		t.Error("want non-empty module_file")
	}
	if len(result.TestFiles) == 0 {
		t.Error("want non-empty test_files")
	}
	// The event bracket rides alongside the file set, off the node's latest
	// task-bearing journal event — an added, so before_head is empty.
	if result.Eid != "e1" || result.Event != "added" {
		t.Errorf("want bracket eid=e1 event=added, got eid=%q event=%q", result.Eid, result.Event)
	}
	if result.BeforeHead != "" {
		t.Errorf("want empty before_head for an added event, got %q", result.BeforeHead)
	}
	if result.AfterHead != "cafe1234" {
		t.Errorf("want after_head cafe1234, got %q", result.AfterHead)
	}
}

func TestFR_MapContext_LiveNode_NoTaskBearingEvent(t *testing.T) {
	specDir := setupMapContextTestSpec(t)

	// Comp2 (ffeeddccbbaa) has a change event in the journal but no
	// task_created receipt referencing it, so it carries no task-bearing
	// event — the file set still resolves normally, but the bracket is null.
	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, "ffeeddccbbaa")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	var result mapping.ContextResult
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if result.Removed {
		t.Fatal("want live result, got Removed=true")
	}
	if result.ArchFile == "" {
		t.Error("want non-empty arch_file")
	}
	if result.Eid != "" || result.Event != "" || result.BeforeHead != "" || result.AfterHead != "" {
		t.Errorf("want null bracket fields for a node with no task-bearing event, got %+v", result)
	}
}

func TestFR_MapContext_RemovedNode(t *testing.T) {
	specDir := setupMapContextTestSpec(t)

	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, "dddddddddddd")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}

	var result mapping.ContextResult
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if !result.Removed {
		t.Fatal("want removed result, got Removed=false")
	}
	if result.Name != "Retired" || result.NodeType != "component" || result.Module != "alpha" {
		t.Errorf("want biography fields, got %+v", result)
	}
	if result.Proposal != "prop3" {
		t.Errorf("want removing proposal prop3, got %q", result.Proposal)
	}
	if result.Eid != "e3" || result.Event != "removed" {
		t.Errorf("want bracket eid=e3 event=removed, got eid=%q event=%q", result.Eid, result.Event)
	}
	if result.AfterHead != "cafe5678" || result.BeforeHead != "babe0000" {
		t.Errorf("want git_head refs bracketing the final change, got before=%q after=%q", result.BeforeHead, result.AfterHead)
	}
}

func TestFR_MapContext_UnknownKey(t *testing.T) {
	specDir := setupMapContextTestSpec(t)

	_, err := runSpex(t, "map", "context", "--spec-dir", specDir, "deadbeefdead")
	if err == nil {
		t.Fatal("want error for unknown key, got nil")
	}
}

// buildSpexBinary compiles the spex CLI to a fresh subdirectory of the
// repo's gitignored bin/ dir (not the process temp dir, which may be
// mounted noexec) and returns the binary path. True subprocesses, each
// with their own stdout, are required to exercise concurrent CLI
// invocations: the RunE handlers encode straight to the process-global
// os.Stdout, which in-process concurrent goroutines would race on.
func buildSpexBinary(t *testing.T) string {
	t.Helper()
	binRoot := filepath.Join("..", "..", "bin")
	if err := os.MkdirAll(binRoot, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", binRoot, err)
	}
	binDir, err := os.MkdirTemp(binRoot, "spex-test-")
	if err != nil {
		t.Fatalf("mkdir temp bin dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(binDir) })

	binPath := filepath.Join(binDir, "spex")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build spex binary: %v\n%s", err, out)
	}
	return binPath
}

func TestFR_MapCommand_ConcurrentInvocations(t *testing.T) {
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestJournal(t, dir, []string{
		`{"event":"added","eid":"e1","node":"a1b2c3d4e5f6","name":"Comp1","node_type":"component","module":"m","before":null,"after":"h1","git_head":"g1","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"task-1"}`,
		`{"event":"added","eid":"e2","node":"0f1e2d3c4b5a","name":"Comp2","node_type":"component","module":"m","before":null,"after":"h2","git_head":"g2","proposal":"p1"}`,
		`{"event":"task_created","for":"e2","task_id":"task-2"}`,
	})

	binPath := buildSpexBinary(t)
	wantTask := map[string]string{"a1b2c3d4e5f6": "task-1", "0f1e2d3c4b5a": "task-2"}
	keys := []string{"a1b2c3d4e5f6", "0f1e2d3c4b5a"}

	var wg sync.WaitGroup
	outs := make([]string, len(keys))
	errs := make([]error, len(keys))
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key string) {
			defer wg.Done()
			out, err := exec.Command(binPath, "map", "get", "--spec-dir", dir, key).Output()
			outs[i] = string(out)
			errs[i] = err
		}(i, key)
	}
	wg.Wait()

	for i, key := range keys {
		if errs[i] != nil {
			t.Fatalf("key %s: want no error, got %v", key, errs[i])
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(outs[i]), &got); err != nil {
			t.Fatalf("key %s: output should be valid JSON: %v\noutput: %s", key, err, outs[i])
		}
		if got["node"] != key {
			t.Errorf("key %s: want node %v, got %v", key, key, got["node"])
		}
		if got["task_id"] != wantTask[key] {
			t.Errorf("key %s: want task_id %s, got %v", key, wantTask[key], got["task_id"])
		}
	}
}

func TestFR_MapCommand_NoSubcommand(t *testing.T) {
	_, err := runSpex(t, "map")
	// cobra prints help for group commands with no subcommand — no error
	// but also no action taken
	if err != nil {
		t.Fatalf("map with no subcommand should not error, got %v", err)
	}
}

// --- context --render ---

// copyFixtureTree copies the fixture directory src to dst, skipping golden.md.
func copyFixtureTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		out := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(out, 0755)
		}
		if rel == "golden.md" {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0644)
	})
	if err != nil {
		t.Fatalf("copy fixture %s: %v", src, err)
	}
}

// copyRenderFixture copies the committed render_units fixture into
// <tmp>/spec and seeds a project state beside it, whose journal pairs the
// fixture's component with a task and remembers one removed node.
func copyRenderFixture(t *testing.T) (specDir string) {
	t.Helper()
	specDir = filepath.Join(t.TempDir(), "spec")
	copyFixtureTree(t, unitsFixture, specDir)
	seedMapSnapshot(t, specDir)
	writeTestJournal(t, specDir, []string{
		`{"event":"added","eid":"e1","node":"ccccccccccc1","name":"Comp","node_type":"component","module":"alpha","before":null,"after":"h1","git_head":"beef0001","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"abc-123"}`,
		`{"event":"added","eid":"e3","node":"999999999999","name":"Widget","node_type":"component","module":"alpha","before":null,"after":"h3","git_head":"beef0001","proposal":"p1"}`,
		`{"event":"task_created","for":"e3","task_id":"abc-777"}`,
		`{"event":"removed","eid":"e4","node":"999999999999","name":"Widget","node_type":"component","module":"alpha","before":"h3","after":null,"git_head":"cafe1234","proposal":"p2"}`,
	})
	return specDir
}

// baselineFixture is the format-conformance pair — lifecycle and adapters
// written as owned, ordered units — that the validator tests commit.
const baselineFixture = "../../validator/testdata/format_baseline"

// Identity hashes of the baseline's one component per module.
const (
	baselineJournal = "c3efdc1aa47f" // lifecycle's Journal
	baselineWriter  = "bb59e9f33a5b" // adapters' Writer
)

// copyBaselineFixture copies the baseline pair into <tmp>/spec and seeds a
// project state beside it whose journal pairs each module's component with
// a task.
func copyBaselineFixture(t *testing.T) (specDir string) {
	t.Helper()
	specDir = filepath.Join(t.TempDir(), "spec")
	copyFixtureTree(t, baselineFixture, specDir)
	seedMapSnapshot(t, specDir)
	writeTestJournal(t, specDir, []string{
		`{"event":"added","eid":"e1","node":"c3efdc1aa47f","name":"Journal","node_type":"component","module":"lifecycle","before":null,"after":"h1","git_head":"beef0001","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"task-journal"}`,
		`{"event":"added","eid":"e2","node":"bb59e9f33a5b","name":"Writer","node_type":"component","module":"adapters","before":null,"after":"h2","git_head":"beef0001","proposal":"p1"}`,
		`{"event":"task_created","for":"e2","task_id":"task-writer"}`,
	})
	return specDir
}

// runMapSpexStderr runs the spex command tree capturing stdout, stderr and
// the error, since runSpex discards stderr.
func runMapSpexStderr(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	binPath := buildSpexBinary(t)
	cmd := exec.Command(binPath, args...)
	var so, se strings.Builder
	cmd.Stdout = &so
	cmd.Stderr = &se
	err = cmd.Run()
	return so.String(), se.String(), err
}

// One golden bundle per baseline module. The adapters bundle also carries
// units its leaf references from another module: Writer's rationale cites
// lifecycle's append-only unit, and its statement cites a project-level
// exit-code unit.
func TestFR_MapContext_Render_GoldenBundle(t *testing.T) {
	specDir := copyBaselineFixture(t)

	for _, tt := range []struct {
		module, hash, taskID, golden string
	}{
		{"lifecycle", baselineJournal, "task-journal", "map_render_lifecycle_golden.md"},
		{"adapters", baselineWriter, "task-writer", "map_render_adapters_golden.md"},
	} {
		t.Run(tt.module, func(t *testing.T) {
			out, err := runSpex(t, "map", "context", "--spec-dir", specDir, tt.hash, "--render")
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			if want := readGolden(t, tt.golden); out != want {
				t.Fatalf("rendered bundle differs from golden\n--- got ---\n%s\n--- want ---\n%s", out, want)
			}
			if strings.Contains(out, "[[") {
				t.Fatalf("link syntax survived in output:\n%s", out)
			}

			// By task id: the same bundle.
			byTask, err := runSpex(t, "map", "context", "--spec-dir", specDir, "--render", tt.taskID)
			if err != nil {
				t.Fatalf("by task id: %v", err)
			}
			if byTask != out {
				t.Fatalf("task-id bundle differs from hash bundle:\n%s", byTask)
			}
		})
	}

	// The cross-module part of the contract, named: the adapters bundle holds
	// the lifecycle unit and the project-level unit its leaf references.
	adapters := readGolden(t, "map_render_adapters_golden.md")
	for _, want := range []string{"The history is append only and never rewritten.", "A failed apply exits with exit 1."} {
		if !strings.Contains(adapters, want) {
			t.Errorf("adapters golden should carry the referenced unit %q", want)
		}
	}
}

// Without --render the command prints the JSON blob of paths and bracket
// exactly as it did before units existed: every key, in order, with the
// same absolute paths. Lifecycle's module gains a data flow using Journal
// and the journal a modification, so test_files, flow_files and both heads
// are all present.
func TestFR_MapContext_PlainJSONUnchanged(t *testing.T) {
	specDir := copyBaselineFixture(t)
	modDir := filepath.Join(specDir, "lifecycle")

	modPath := filepath.Join(modDir, "module.json")
	raw, err := os.ReadFile(modPath)
	if err != nil {
		t.Fatal(err)
	}
	var mod map[string]any
	if err := json.Unmarshal(raw, &mod); err != nil {
		t.Fatal(err)
	}
	mod["data_flows"] = []any{map[string]any{
		"id": "f40000000001", "name": "Replay", "description": "Replay.",
		"content": "flow_replay.md", "uses": []string{baselineJournal},
	}}
	raw, err = json.MarshalIndent(mod, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modPath, raw, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modDir, "flow_replay.md"), []byte("# Replay\n"), 0644); err != nil {
		t.Fatal(err)
	}
	writeTestJournal(t, specDir, []string{
		`{"event":"added","eid":"e1","node":"c3efdc1aa47f","name":"Journal","node_type":"component","module":"lifecycle","before":null,"after":"h1","git_head":"beef0001","proposal":"p1"}`,
		`{"event":"task_created","for":"e1","task_id":"task-journal"}`,
		`{"event":"modified","eid":"e2","node":"c3efdc1aa47f","name":"Journal","node_type":"component","module":"lifecycle","before":"h1","after":"h2","git_head":"beef0002","proposal":"p2"}`,
		`{"event":"task_created","for":"e2","task_id":"task-journal-2"}`,
	})

	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, baselineJournal)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	want := fmt.Sprintf(`{
  "arch_file": %q,
  "test_files": [
    %q
  ],
  "flow_files": [
    %q
  ],
  "module_file": %q,
  "eid": "e2",
  "event": "modified",
  "before_head": "beef0001",
  "after_head": "beef0002"
}
`, filepath.Join(modDir, "arch_journal.md"), filepath.Join(modDir, "test_journal.md"),
		filepath.Join(modDir, "flow_replay.md"), modPath)
	if out != want {
		t.Fatalf("plain JSON blob changed\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
}

func TestFR_MapContext_Render_RemovedAndUnknownRefused(t *testing.T) {
	specDir := copyRenderFixture(t)
	for _, tt := range []struct {
		name, key, wantStderr string
	}{
		{"removed node", "999999999999", "999999999999"},
		{"unknown key", "deadbeefdead", "deadbeefdead"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, err := runMapSpexStderr(t, "map", "context", "--spec-dir", specDir, tt.key, "--render")
			var ee *exec.ExitError
			if !errorsAsExit(err, &ee) || ee.ExitCode() != 1 {
				t.Fatalf("want exit 1, got %v", err)
			}
			if stdout != "" {
				t.Errorf("stdout should be empty, got %q", stdout)
			}
			if !strings.Contains(stderr, tt.wantStderr) {
				t.Errorf("stderr should name %s, got %q", tt.wantStderr, stderr)
			}
			if tt.name == "removed node" && !strings.Contains(stderr, "no leaf to render") {
				t.Errorf("stderr should say there is no leaf to render, got %q", stderr)
			}
		})
	}

	// The removed node's biography is still served without --render.
	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, "999999999999")
	if err != nil {
		t.Fatalf("removed node without --render: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got["name"] != "Widget" || got["eid"] != "e4" || got["event"] != "removed" {
		t.Errorf("biography/bracket wrong: %s", out)
	}
}

func TestFR_MapContext_Render_RequirementRendersUnitRefused(t *testing.T) {
	specDir := copyRenderFixture(t)

	out, err := runSpex(t, "map", "context", "--spec-dir", specDir, "aabbccddeeff", "--render")
	if err != nil {
		t.Fatalf("requirement --render: %v", err)
	}
	for _, want := range []string{"The requirement statement.", "Because of"} {
		if !strings.Contains(out, want) {
			t.Errorf("requirement bundle should contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "[[") {
		t.Errorf("link syntax survived:\n%s", out)
	}

	stdout, stderr, err := runMapSpexStderr(t, "map", "context", "--spec-dir", specDir, "c00000000002", "--render")
	var ee *exec.ExitError
	if !errorsAsExit(err, &ee) || ee.ExitCode() != 1 {
		t.Fatalf("unit key: want exit 1, got %v", err)
	}
	if stdout != "" {
		t.Errorf("unit key: stdout should be empty, got %q", stdout)
	}
	if !strings.Contains(stderr, "aabbccddeeff") {
		t.Errorf("unit key: stderr should name the owner as the key to pass, got %q", stderr)
	}
}

// `spex map` with no subcommand is a dispatcher and a help page: it opens
// nothing, so it cannot fail for want of a journal or a project.
func TestFR_MapCommand_NoSubcommandNeedsNoProject(t *testing.T) {
	empty := t.TempDir()
	binPath, err := filepath.Abs(buildSpexBinary(t))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binPath, "map", "--spec-dir", filepath.Join(empty, "spec"))
	cmd.Dir = empty
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("map with no subcommand should not fail: %v\n%s", err, out)
	}
	for _, sub := range []string{"get", "list", "context"} {
		if !strings.Contains(string(out), sub) {
			t.Errorf("help should list %q:\n%s", sub, out)
		}
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Errorf("help created files in %s: %v", empty, entries)
	}
}

func errorsAsExit(err error, target **exec.ExitError) bool {
	ee, ok := err.(*exec.ExitError)
	if ok {
		*target = ee
	}
	return ok
}

// --- test_map_command.md: gap-filling scenarios ---

// mapCmdJournal is the populated journal of test_map_command.md's Setup:
// several live nodes with task_created receipts, one removed node with its
// full biography, one registered event with its epic task_created, and one
// legacy epic receipt keyed by proposal slug.
func mapCmdJournal() []string {
	return []string{
		`{"event":"added","eid":"e1","node":"aabbccddeeff","name":"Comp1","node_type":"component","module":"alpha","before":null,"after":"h1","git_head":"cafe1234","proposal":"prop1"}`,
		`{"event":"task_created","for":"e1","task_id":"test-abc"}`,
		`{"event":"added","eid":"e2","node":"dddddddddddd","name":"Retired","node_type":"component","module":"alpha","before":null,"after":"h2","git_head":"babe0000","proposal":"prop2"}`,
		`{"event":"task_created","for":"e2","task_id":"test-def"}`,
		`{"event":"removed","eid":"e3","node":"dddddddddddd","name":"Retired","node_type":"component","module":"alpha","before":"h2","after":null,"git_head":"cafe5678","proposal":"prop3"}`,
		`{"event":"registered","eid":"e4","proposal":"2026-08-11-slug","git_head":"g4"}`,
		`{"event":"task_created","for":"e4","task_id":"epic-1"}`,
		`{"event":"added","eid":"e5","node":"0f1e2d3c4b5a","name":"Comp3","node_type":"component","module":"beta","before":null,"after":"h5","git_head":"feed0005","proposal":"prop5"}`,
		`{"event":"task_created","for":"e5","task_id":"test-ghi"}`,
		`{"event":"task_created","proposal":"legacy-slug","task_id":"epic-legacy"}`,
	}
}

func setupMapCmdFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	seedMapSnapshot(t, dir)
	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"},
			{"id": "000000000002", "name": "beta", "path": "beta"}
		]
	}`)
	for _, m := range []string{"alpha", "beta"} {
		if err := os.MkdirAll(filepath.Join(dir, m), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(dir, "alpha"), "module.json", `{
		"name": "alpha",
		"components": [
			{"id": "aabbccddeeff", "name": "Comp1", "content": "arch_comp1.md"}
		],
		"data_flows": [
			{"id": "444444444444", "name": "Flow1", "content": "flow_one.md", "uses": ["aabbccddeeff"]}
		],
		"test_sections": [
			{"id": "333333333333", "name": "Comp1 tests", "content": "test_comp1.md", "describes": ["aabbccddeeff"]}
		]
	}`)
	writeTestFile(t, filepath.Join(dir, "alpha"), "arch_comp1.md", "# Comp1\n")
	writeTestFile(t, filepath.Join(dir, "alpha"), "flow_one.md", "# Flow1\n")
	writeTestFile(t, filepath.Join(dir, "alpha"), "test_comp1.md", "# Comp1 tests\n")
	writeTestFile(t, filepath.Join(dir, "beta"), "module.json", `{
		"name": "beta",
		"components": [
			{"id": "0f1e2d3c4b5a", "name": "Comp3", "content": "arch_comp3.md"}
		]
	}`)
	writeTestFile(t, filepath.Join(dir, "beta"), "arch_comp3.md", "# Comp3\n")
	writeTestJournal(t, dir, mapCmdJournal())
	return dir
}

// TestFR_MapGet_CarriesFoldedLinkage: get by identity hash carries the
// node's identity hash, task id, name, node_type, module, and the sourcing
// event's git_head and proposal — on one line.
func TestFR_MapGet_CarriesFoldedLinkage(t *testing.T) {
	dir := setupMapCmdFixture(t)

	out, err := runSpex(t, "map", "get", "--spec-dir", dir, "aabbccddeeff")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if strings.Count(strings.TrimRight(out, "\n"), "\n") != 0 {
		t.Errorf("want one-line output, got %q", out)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	want := map[string]any{
		"node":      "aabbccddeeff",
		"task_id":   "test-abc",
		"name":      "Comp1",
		"node_type": "component",
		"module":    "alpha",
		"git_head":  "cafe1234",
		"proposal":  "prop1",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: want %v, got %v (output %s)", k, v, got[k], out)
		}
	}
}

// TestFR_MapGet_ExitCodeOne runs the real binary: an unknown key and an
// integer-shaped key both exit with code 1, the error naming the key.
func TestFR_MapGet_ExitCodeOne(t *testing.T) {
	dir := setupMapCmdFixture(t)
	for _, key := range []string{"deadbeefdead", "1"} {
		t.Run(key, func(t *testing.T) {
			stdout, stderr, err := runMapSpexStderr(t, "map", "get", "--spec-dir", dir, key)
			var ee *exec.ExitError
			if !errorsAsExit(err, &ee) {
				t.Fatalf("want an exit error, got %v", err)
			}
			if ee.ExitCode() != 1 {
				t.Errorf("want exit code 1, got %d", ee.ExitCode())
			}
			if stdout != "" {
				t.Errorf("want empty stdout, got %q", stdout)
			}
			if !strings.Contains(stderr, key) {
				t.Errorf("want stderr naming key %q, got %q", key, stderr)
			}
		})
	}
}

// TestFR_MapList_JournalOrder: one entry per task-bearing node, in journal
// order, from the Setup journal.
func TestFR_MapList_JournalOrder(t *testing.T) {
	dir := setupMapCmdFixture(t)

	out, err := runSpex(t, "map", "list", "--spec-dir", dir)
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	var entries []map[string]any
	if err := json.Unmarshal([]byte(out), &entries); err != nil {
		t.Fatalf("output should be valid JSON array: %v\noutput: %s", err, out)
	}
	// Node-keyed entries are named by their identity hash, epics (no node)
	// by their proposal slug.
	var keys []string
	for _, e := range entries {
		if n, ok := e["node"].(string); ok {
			keys = append(keys, n)
		} else {
			keys = append(keys, fmt.Sprint(e["proposal"]))
		}
	}
	want := []string{"aabbccddeeff", "dddddddddddd", "2026-08-11-slug", "0f1e2d3c4b5a", "legacy-slug"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Errorf("want entries in journal order %v, got %v", want, keys)
	}
}

// TestFR_MapContext_LiveNode_PathsFromSpec: every path derives from the
// spec — arch file from the component's content, test and flow files from
// describes/uses, the module file — each under its module's directory; the
// bracket rides alongside, and a task-id key answers the same as the hash.
func TestFR_MapContext_LiveNode_PathsFromSpec(t *testing.T) {
	dir := setupMapCmdFixture(t)

	out, err := runSpex(t, "map", "context", "--spec-dir", dir, "aabbccddeeff")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	var got mapping.ContextResult
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	wantPath := func(name string) string { return filepath.Join(dir, "alpha", name) }
	if got.ArchFile != wantPath("arch_comp1.md") {
		t.Errorf("arch_file: want %s, got %s", wantPath("arch_comp1.md"), got.ArchFile)
	}
	if len(got.TestFiles) != 1 || got.TestFiles[0] != wantPath("test_comp1.md") {
		t.Errorf("test_files: want [%s], got %v", wantPath("test_comp1.md"), got.TestFiles)
	}
	if len(got.FlowFiles) != 1 || got.FlowFiles[0] != wantPath("flow_one.md") {
		t.Errorf("flow_files: want [%s], got %v", wantPath("flow_one.md"), got.FlowFiles)
	}
	if got.ModuleFile != wantPath("module.json") {
		t.Errorf("module_file: want %s, got %s", wantPath("module.json"), got.ModuleFile)
	}
	if got.Eid != "e1" || got.Event != "added" || got.AfterHead != "cafe1234" || got.BeforeHead != "" {
		t.Errorf("want bracket e1/added/-/cafe1234, got %+v", got)
	}

	byTask, err := runSpex(t, "map", "context", "--spec-dir", dir, "test-abc")
	if err != nil {
		t.Fatalf("task-id key: want no error, got %v", err)
	}
	if byTask != out {
		t.Errorf("task-id context should equal hash context:\n%s\nvs\n%s", byTask, out)
	}
}

// TestFR_MapContext_NoBracketIsNull: a live node with no task-bearing
// event carries no bracket values — null (or absent) under jq semantics.
func TestFR_MapContext_NoBracketIsNull(t *testing.T) {
	dir := setupMapCmdFixture(t)
	// Drop the task receipt for Comp1: its change event stays, but it no
	// longer bears a task.
	lines := mapCmdJournal()
	writeTestJournal(t, dir, append(lines[:1:1], lines[2:]...))

	out, err := runSpex(t, "map", "context", "--spec-dir", dir, "aabbccddeeff")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if raw["arch_file"] == nil || raw["module_file"] == nil {
		t.Errorf("file set should resolve normally, got %s", out)
	}
	for _, k := range []string{"eid", "event", "before_head", "after_head"} {
		if v, ok := raw[k]; ok && v != nil {
			t.Errorf("%s: want absent or JSON null, got %#v", k, v)
		}
	}
}

// TestFR_MapGet_OutputFormat: get output is one valid JSON document — what
// `jq .` consumes — whose keys are limited to the mapEntryView shape that
// arch_map_command.md documents (all string-valued except the boolean
// `removed`), with task_id always present.
func TestFR_MapGet_OutputFormat(t *testing.T) {
	dir := setupMapCmdFixture(t)

	for _, key := range []string{"aabbccddeeff", "test-abc", "epic-1", "epic-legacy"} {
		out, err := runSpex(t, "map", "get", "--spec-dir", dir, key)
		if err != nil {
			t.Fatalf("%s: want no error, got %v", key, err)
		}
		if !strings.HasSuffix(out, "\n") {
			t.Errorf("%s: want newline-terminated output, got %q", key, out)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%s: output should be valid JSON: %v\noutput: %s", key, err, out)
		}
		allowed := map[string]bool{"node": true, "proposal": true, "task_id": true, "name": true,
			"node_type": true, "module": true, "git_head": true, "removed": true}
		for k, v := range got {
			if !allowed[k] {
				t.Errorf("%s: unexpected key %q in %s", key, k, out)
			}
			if _, isStr := v.(string); !isStr && k != "removed" {
				t.Errorf("%s: key %q should be a string, got %T", key, k, v)
			}
		}
		if got["task_id"] == nil {
			t.Errorf("%s: task_id is required, got %s", key, out)
		}
	}
}

// TestFR_MapCommand_ConcurrentReadsLeaveJournalUntouched: concurrent reads leave the
// append-only journal byte-for-byte untouched.
func TestFR_MapCommand_ConcurrentReadsLeaveJournalUntouched(t *testing.T) {
	dir := setupMapCmdFixture(t)
	journal := filepath.Join(projectStateDir(dir), lifecycle.JournalFileName)
	before, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	binPath := buildSpexBinary(t)

	var wg sync.WaitGroup
	for _, key := range []string{"aabbccddeeff", "0f1e2d3c4b5a", "epic-1", "test-ghi"} {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			if out, err := exec.Command(binPath, "map", "get", "--spec-dir", dir, key).CombinedOutput(); err != nil {
				t.Errorf("key %s: %v\n%s", key, err, out)
			}
		}(key)
	}
	wg.Wait()

	after, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("reads must not modify the journal")
	}
	entries, err := os.ReadDir(projectStateDir(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.Contains(e.Name(), "lock") {
			t.Errorf("reads must take no lock, found %s", e.Name())
		}
	}
}
