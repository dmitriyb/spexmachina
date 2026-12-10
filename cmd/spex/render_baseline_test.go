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
	// One edge to the owner: exactly one outgoing edge per unit, typed owner.
	outgoing := map[string][]map[string]any{}
	for _, e := range g.Edges {
		if from, _ := e["from"].(string); strings.Contains(from, ":claim:") {
			outgoing[from] = append(outgoing[from], e)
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
		edges := outgoing[id]
		if len(edges) != 1 {
			t.Errorf("unit %s has %d outgoing edges, want exactly 1 to its owner", id, len(edges))
			continue
		}
		if typ, _ := edges[0]["type"].(string); typ != "owner" {
			t.Errorf("unit %s: outgoing edge type %q, want %q", id, typ, "owner")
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
	// Match each slim unit to the full graph's unit by bare id; its module is
	// the `module:<name>:` prefix of the full id, absent for a project-owned unit.
	full := map[string]string{}
	for _, u := range units {
		id, _ := u["id"].(string)
		full[id[strings.LastIndex(id, ":")+1:]] = id
	}
	for _, u := range slimUnits {
		for _, key := range []string{"id", "type", "name"} {
			if s, _ := u[key].(string); s == "" {
				t.Errorf("slim unit %v lacks %q", u, key)
			}
		}
		bare, _ := u["id"].(string)
		fullID, ok := full[bare]
		if !ok {
			t.Errorf("slim unit %q is not a unit of the full graph", bare)
			continue
		}
		wantModule := ""
		if rest, ok := strings.CutPrefix(fullID, "module:"); ok {
			wantModule, _, _ = strings.Cut(rest, ":")
		}
		if got, _ := u["module"].(string); got != wantModule {
			t.Errorf("slim unit %s: module %q, want %q (from %s)", bare, got, wantModule, fullID)
		}
	}
	if len(full) != len(units) {
		t.Errorf("full graph unit ids are not unique by bare id: %d of %d", len(full), len(units))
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
