package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unitsFixture = "testdata/render_units"

func readGolden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// S12: a migrated module renders as text, equal to its golden file.
func TestFR1_S12_MigratedModuleRendersAsGolden(t *testing.T) {
	out, stderr, err := runRenderSpex(t, "render", "--spec-dir", unitsFixture, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr should be empty, got %q", stderr)
	}
	if want := readGolden(t, "render_units/golden.md"); out != want {
		t.Fatalf("markdown differs from golden\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
	if strings.Contains(out, "[[") {
		t.Fatalf("link syntax survived in output:\n%s", out)
	}
}

// S13: an unmigrated spec renders exactly as the binary that predates units.
func TestFR1_S13_UnmigratedSpecRendersAsBefore(t *testing.T) {
	dir := setupRenderSpec(t)
	out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if want := readGolden(t, "render_legacy_golden.md"); out != want {
		t.Fatalf("markdown differs from the pre-units rendering\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
}

// S14: units reach the JSON graph (full and slim) and not DOT.
func TestNFR4_S14_UnitsReachJSONNotDOT(t *testing.T) {
	const unitCount = 8 // 7 in alpha/claims.json + 1 in claims.json

	out, _, err := runRenderSpex(t, "render", "--spec-dir", unitsFixture, "--format", "json")
	if err != nil {
		t.Fatalf("json: want no error, got %v", err)
	}
	var full struct {
		Nodes []map[string]any `json:"nodes"`
		Edges []struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"edges"`
	}
	if err := json.Unmarshal([]byte(out), &full); err != nil {
		t.Fatalf("json output invalid: %v", err)
	}
	claimIDs := map[string]bool{}
	for _, n := range full.Nodes {
		if n["type"] != "claim" {
			continue
		}
		claimIDs[n["id"].(string)] = true
		if _, ok := n["text"]; !ok {
			t.Errorf("claim node %v carries no text", n["id"])
		}
		if _, ok := n["kind"]; !ok && n["name"] == "aaaaaaaaaaa1" {
			t.Errorf("claim node %v carries no kind", n["id"])
		}
	}
	if len(claimIDs) != unitCount {
		t.Fatalf("want %d claim nodes, got %d", unitCount, len(claimIDs))
	}
	owned := map[string]int{}
	for _, e := range full.Edges {
		if claimIDs[e.From] {
			owned[e.From]++
		}
		if claimIDs[e.To] {
			owned[e.To]++
		}
	}
	for id := range claimIDs {
		// The project exit code's owner is deliberately absent from the
		// graph, so it has no node to draw an edge to.
		if id == "project:claim:e00000000001" {
			continue
		}
		if owned[id] == 0 {
			t.Errorf("claim %s has no edge to its owner", id)
		}
	}

	slim, _, err := runRenderSpex(t, "render", "--spec-dir", unitsFixture, "--format", "json", "--slim")
	if err != nil {
		t.Fatalf("slim: want no error, got %v", err)
	}
	var sl struct {
		Nodes []map[string]string `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(slim), &sl); err != nil {
		t.Fatalf("slim output invalid: %v", err)
	}
	slimClaims := 0
	for _, n := range sl.Nodes {
		if n["type"] == "claim" {
			slimClaims++
			if n["id"] == "" || n["name"] == "" {
				t.Errorf("slim claim missing id or name: %v", n)
			}
		}
	}
	if slimClaims != unitCount {
		t.Fatalf("slim: want %d claim nodes, got %d", unitCount, slimClaims)
	}

	dot, _, err := runRenderSpex(t, "render", "--spec-dir", unitsFixture, "--format", "dot")
	if err != nil {
		t.Fatalf("dot: want no error, got %v", err)
	}
	if strings.Contains(dot, "claim") {
		t.Fatalf("DOT output should carry no unit:\n%s", dot)
	}
	for id := range claimIDs {
		bare := id[strings.LastIndex(id, ":")+1:]
		if strings.Contains(dot, bare) {
			t.Errorf("DOT output mentions unit %s", bare)
		}
	}
}

// E6: diagnostics never mix into stdout; a component with no implements
// edge still renders cleanly and stdout holds only the document.
func TestNFR4_E6_StdoutHoldsOnlyRenderedContent(t *testing.T) {
	dir := setupRenderSpec(t)
	writeTestFile(t, filepath.Join(dir, "beta"), "module.json", `{
		"name": "beta",
		"components": [{"id": "aabbccddeeff", "name": "Consumer", "content": "arch_consumer.md"}]
	}`)
	out, stderr, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if !strings.HasPrefix(out, "# test-project") || !strings.Contains(out, "Consumes output.") {
		t.Fatalf("stdout should hold the rendered document, got: %.80s", out)
	}
	for _, diag := range []string{"warning", "Warning", "error"} {
		if strings.Contains(out, diag) {
			t.Errorf("diagnostic text %q leaked into stdout", diag)
		}
	}
	_ = stderr // diagnostics, if any, are on the separate buffer
}

// RenderCommand contract: flag errors are decided before a single file is
// read, so they win over an unreadable spec directory.
func TestFR1_FlagsCheckedBeforeSpecRead(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nonexistent")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown format", []string{"--format", "xml"}, `unknown format "xml"`},
		{"slim on markdown", []string{"--slim"}, "--slim requires --format json"},
		{"slim on dot", []string{"--format", "dot", "--slim"}, "--slim requires --format json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"render", "--spec-dir", missing}, tt.args...)
			out, _, err := runRenderSpex(t, args...)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want error containing %q, got %v", tt.want, err)
			}
			if out != "" {
				t.Fatalf("stdout should be empty, got %q", out)
			}
		})
	}
}

// RenderCommand contract: never consults the lifecycle pre-flight — it
// renders a spec directory with no project root state (.spex/) beside it.
func TestFR1_RenderNeedsNoProjectState(t *testing.T) {
	dir := setupRenderSpec(t)
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), ".spex")); err == nil {
		t.Fatal("precondition: no .spex beside the fixture")
	}
	if _, _, err := runRenderSpex(t, "render", "--spec-dir", dir); err != nil {
		t.Fatalf("want no error without .spex, got %v", err)
	}
}
