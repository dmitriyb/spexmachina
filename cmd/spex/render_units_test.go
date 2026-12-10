package main

import (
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

// Rendering units: no flag is added for units. A module carrying units
// renders as prose through the same invocation that renders an unmigrated one.
func TestFR1_UnitsRenderAsProseWithoutNewFlag(t *testing.T) {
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

// Rendering units: an unmigrated spec renders through the same invocation,
// byte for byte as the binary that predates units.
func TestFR1_UnmigratedSpecRendersUnchanged(t *testing.T) {
	dir := setupRenderSpec(t)
	out, _, err := runRenderSpex(t, "render", "--spec-dir", dir, "--format", "markdown")
	if err != nil {
		t.Fatalf("want no error, got %v", err)
	}
	if want := readGolden(t, "render_legacy_golden.md"); out != want {
		t.Fatalf("markdown differs from the pre-units rendering\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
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
