package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// baselineSpecDir is the format-conformance pair — lifecycle and adapters
// written as owned, ordered units at spec_version 2 — that the validator
// tests commit. Render reads it in place and writes nothing.
const baselineSpecDir = "../../validator/testdata/format_baseline"

type renderedGraph struct {
	Nodes []map[string]any `json:"nodes"`
	Edges []map[string]any `json:"edges"`
}

func parseRenderedGraph(t *testing.T, out string) renderedGraph {
	t.Helper()
	var g renderedGraph
	if err := json.Unmarshal([]byte(out), &g); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%.200s", err, out)
	}
	return g
}

// unitNodes returns the nodes of type claim.
func unitNodes(g renderedGraph) []map[string]any {
	var units []map[string]any
	for _, n := range g.Nodes {
		if n["type"] == "claim" {
			units = append(units, n)
		}
	}
	return units
}

// S2: markdown carries the project heading, project requirements, per-module
// sections and inlined arch/flow content, but no test_section content.
func TestFR1_S2_MarkdownSections(t *testing.T) {
	dir := setupRenderSpec(t)
	out, stderr, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr should be empty, got %q", stderr)
	}
	for _, want := range []string{
		"# test-project",
		"Parse input",
		"## Module: alpha",
		"## Module: beta",
		"Parses input.",    // arch_parser.md
		"Builds output.",   // arch_builder.md
		"Consumes output.", // arch_consumer.md
		"Data flow.",       // flow_build.md
	} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown should contain %q\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"Tests the parser.", "Tests the consumer."} {
		if strings.Contains(out, unwanted) {
			t.Errorf("markdown must not render test sections, found %q", unwanted)
		}
	}
}

// S5: no file is created or modified in the spec directory, and nothing is
// created in the working directory.
func TestNFR4_S5_NoSideEffects(t *testing.T) {
	dir := setupRenderSpec(t)
	work := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })

	snapshot := func(root string) map[string]string {
		files := map[string]string{}
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			b, _ := os.ReadFile(p)
			files[p] = string(b)
			return nil
		})
		return files
	}
	before := snapshot(dir)

	for _, format := range []string{"markdown", "dot", "json"} {
		if _, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", format); err != nil {
			t.Fatalf("--format %s: %v", format, err)
		}
	}

	after := snapshot(dir)
	if len(after) != len(before) {
		t.Fatalf("spec directory file count changed: %d -> %d", len(before), len(after))
	}
	for p, content := range before {
		if after[p] != content {
			t.Errorf("render modified %s", p)
		}
	}
	if entries, _ := os.ReadDir(work); len(entries) != 0 {
		t.Fatalf("render created files in the working directory: %v", entries)
	}
}

// S6: the output is the shape a downstream pipeline consumes — the JSON
// yields a single integer under `.nodes | length`, and the DOT is accepted by
// graphviz when it is installed.
func TestFR3_S6_PipeableOutput(t *testing.T) {
	dir := setupRenderSpec(t)

	t.Run("json nodes length", func(t *testing.T) {
		out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "json")
		if err != nil {
			t.Fatalf("want no error, got %v", err)
		}
		var doc struct {
			Nodes []json.RawMessage `json:"nodes"`
		}
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatalf("stdout is not a single well-formed JSON document: %v", err)
		}
		if len(doc.Nodes) == 0 {
			t.Fatal("`.nodes | length` should be a positive integer, got 0")
		}
		if jq, err := exec.LookPath("jq"); err == nil {
			cmd := exec.Command(jq, ".nodes | length")
			cmd.Stdin = strings.NewReader(out)
			got, err := cmd.Output()
			if err != nil {
				t.Fatalf("jq: %v", err)
			}
			if want := len(doc.Nodes); strings.TrimSpace(string(got)) != itoa(want) {
				t.Fatalf("jq printed %q, want %d", got, want)
			}
		}
	})

	t.Run("dot is accepted by graphviz", func(t *testing.T) {
		dot, err := exec.LookPath("dot")
		if err != nil {
			t.Skip("graphviz is not installed")
		}
		out, _, rerr := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "dot")
		if rerr != nil {
			t.Fatalf("want no error, got %v", rerr)
		}
		cmd := exec.Command(dot, "-Tsvg")
		cmd.Stdin = strings.NewReader(out)
		var svg, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &svg, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("dot -Tsvg: %v\n%s", err, stderr.String())
		}
		if !strings.Contains(svg.String(), "<svg") {
			t.Fatalf("dot did not produce SVG:\n%.200s", svg.String())
		}
	})
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// S7: a positional argument renders nothing.
func TestFR1_S7_PositionalArgumentWritesNothing(t *testing.T) {
	dir := setupRenderSpec(t)
	out, _, err := runRenderSpex(t, "render", dir)
	if err == nil {
		t.Fatal("positional argument should be rejected")
	}
	if out != "" {
		t.Fatalf("nothing should be rendered, got %q", out)
	}
}

// S12: the baseline fixtures render as text, equal to the golden file; no
// link syntax survives.
func TestFR1_S12_BaselineMarkdownEqualsGolden(t *testing.T) {
	out, stderr, err := runRenderSpex(t, "render", "--spec-dir", baselineSpecDir, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if stderr != "" {
		t.Fatalf("stderr should be empty, got %q", stderr)
	}
	if want := readGolden(t, "render_baseline_golden.md"); out != want {
		t.Fatalf("markdown differs from golden\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
	if strings.Contains(out, "[[") || strings.Contains(out, "]]") {
		t.Fatalf("link syntax survived in output:\n%s", out)
	}
}

// S14: units reach the JSON graph and the slim table, and not DOT.
func TestFR3_S14_UnitsReachJSONNotDOT(t *testing.T) {
	jsonOut, _, err := runRenderSpex(t, "render", "--spec-dir", baselineSpecDir, "--format", "json")
	if err != nil {
		t.Fatalf("json: want no error, got %v", err)
	}
	g := parseRenderedGraph(t, jsonOut)
	units := unitNodes(g)
	if len(units) == 0 {
		t.Fatal("JSON graph carries no claim nodes")
	}
	owned := map[string]bool{}
	for _, e := range g.Edges {
		if from, _ := e["from"].(string); strings.Contains(from, ":claim:") {
			owned[from] = true
		}
	}
	for _, u := range units {
		id, _ := u["id"].(string)
		if k, _ := u["kind"].(string); k == "" {
			t.Errorf("unit %s carries no kind", id)
		}
		if txt, _ := u["text"].(string); txt == "" {
			t.Errorf("unit %s carries no text", id)
		}
		if !owned[id] {
			t.Errorf("unit %s has no edge to its owner", id)
		}
	}

	slimOut, _, err := runRenderSpex(t, "render", "--spec-dir", baselineSpecDir, "--format", "json", "--slim")
	if err != nil {
		t.Fatalf("slim: want no error, got %v", err)
	}
	slim := parseRenderedGraph(t, slimOut)
	slimUnits := unitNodes(slim)
	if len(slimUnits) != len(units) {
		t.Fatalf("slim table carries %d units, full graph %d", len(slimUnits), len(units))
	}
	for _, u := range slimUnits {
		for _, key := range []string{"id", "type", "name"} {
			if s, _ := u[key].(string); s == "" {
				t.Errorf("slim unit %v lacks %q", u, key)
			}
		}
	}
	// Module-owned units name their module in the slim table.
	for _, u := range slimUnits {
		if id, _ := u["id"].(string); strings.HasPrefix(id, "f6") {
			if m, _ := u["module"].(string); m == "" {
				t.Errorf("slim module-owned unit %v lacks module", u)
			}
		}
	}

	dotOut, _, err := runRenderSpex(t, "render", "--spec-dir", baselineSpecDir, "--format", "dot")
	if err != nil {
		t.Fatalf("dot: want no error, got %v", err)
	}
	for _, u := range units {
		raw, _ := u["id"].(string)
		bare := raw[strings.LastIndex(raw, ":")+1:]
		if strings.Contains(dotOut, bare) {
			t.Errorf("DOT output mentions unit %s", bare)
		}
		if txt, _ := u["text"].(string); strings.Contains(dotOut, txt) {
			t.Errorf("DOT output carries unit text %q", txt)
		}
	}
}

// E1: an invalid format writes its message and nothing else.
func TestFR1_E1_InvalidFormatMessage(t *testing.T) {
	dir := setupRenderSpec(t)
	out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "xml")
	if err == nil || !strings.Contains(err.Error(), "markdown, dot, json") {
		t.Fatalf("want error listing the valid formats, got %v", err)
	}
	if out != "" {
		t.Fatalf("stdout should be empty, got %q", out)
	}
}

// E6: a spec that draws a warning (a component implementing nothing) still
// renders; stdout carries only the rendered document, every diagnostic stays
// off it.
func TestFR1_E6_StdoutHoldsOnlyRenderedContent(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "project.json", `{"name": "warn-project", "description": "d",
		"modules": [{"id": "000000000001", "name": "m", "path": "m", "description": "M"}]}`)
	modDir := filepath.Join(dir, "m")
	if err := os.MkdirAll(modDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, modDir, "module.json", `{"name": "m", "description": "M",
		"components": [{"id": "aabbccddeeff", "name": "Orphan", "content": "arch_orphan.md"}]}`)
	writeTestFile(t, modDir, "arch_orphan.md", "# Orphan\n\nImplements nothing.\n")

	for _, format := range []string{"markdown", "dot", "json"} {
		t.Run(format, func(t *testing.T) {
			out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", format)
			if err != nil {
				t.Fatalf("want no error, got %v", err)
			}
			switch format {
			case "markdown":
				if !strings.HasPrefix(out, "# warn-project") {
					t.Fatalf("stdout should start with the rendered document, got %.60q", out)
				}
			case "dot":
				if !strings.HasPrefix(out, "digraph spec {") || !strings.HasSuffix(strings.TrimSpace(out), "}") {
					t.Fatalf("stdout should be exactly the DOT graph, got %q", out)
				}
			case "json":
				parseRenderedGraph(t, out) // stdout must be one JSON document
			}
			if strings.Contains(strings.ToLower(out), "warning") {
				t.Fatalf("diagnostics leaked onto stdout:\n%s", out)
			}
		})
	}
}

// E8: an empty --format is consistent: it fails with a message naming the
// format, and writes nothing.
func TestFR1_E8_EmptyFormatRejected(t *testing.T) {
	dir := setupRenderSpec(t)
	out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "")
	if err == nil || !strings.Contains(err.Error(), "invalid format") {
		t.Fatalf("want an invalid-format error, got %v", err)
	}
	if out != "" {
		t.Fatalf("stdout should be empty, got %q", out)
	}
}
