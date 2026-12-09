package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSpecFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestFR3_V1_SpecFormatRange covers test_schema_loading.md's V1 at the
// schema level: the range check and the units-file refusal, each one
// message naming project.json.
func TestFR3_V1_SpecFormatRange(t *testing.T) {
	project := func(version string) string {
		return `{"name":"p"` + version + `,"modules":[{"id":"000000000001","name":"alpha","path":"alpha"}]}`
	}
	tests := []struct {
		name    string
		project string
		units   []string
		wantErr []string // substrings; nil means accepted
	}{
		{"absent version, no units", project(""), nil, nil},
		{"version 1, no units", project(`,"spec_version":1`), nil, nil},
		{"version 2, no units", project(`,"spec_version":2`), nil, nil},
		{"version 2 with module units", project(`,"spec_version":2`), []string{"alpha/claims.json"}, nil},
		{"version 3 is out of range", project(`,"spec_version":3`), nil, []string{"project.json", "3", "1 to 2"}},
		{"version 0 is out of range", project(`,"spec_version":0`), nil, []string{"project.json", "0", "1 to 2"}},
		{"range message wins over units refusal", project(`,"spec_version":3`), []string{"alpha/claims.json"}, []string{"1 to 2"}},
		{"version 1 with module units", project(`,"spec_version":1`), []string{"alpha/claims.json"}, []string{"project.json", "version 2", "alpha/claims.json"}},
		{"absent version with project units", project(""), []string{"claims.json"}, []string{"project.json", "version 2", "claims.json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeSpecFile(t, dir, "project.json", tt.project)
			for _, u := range tt.units {
				writeSpecFile(t, dir, u, `{"units":[]}`)
			}
			err := CheckSpecFormat(dir, DefaultProfile())
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("want error containing %q, got none", tt.wantErr)
			}
			if strings.Contains(err.Error(), "\n") {
				t.Errorf("want one message, got %q", err)
			}
			for _, s := range tt.wantErr {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error %q does not contain %q", err, s)
				}
			}
		})
	}
}

// TestFR3_V1_UnparseableProjectIsNotThisChecksToReport: a missing or
// undecodable project.json is left to the conformance checks.
func TestFR3_V1_UnparseableProjectIsNotThisChecksToReport(t *testing.T) {
	if err := CheckSpecFormat(t.TempDir(), DefaultProfile()); err != nil {
		t.Errorf("missing project.json: %v", err)
	}
	dir := t.TempDir()
	writeSpecFile(t, dir, "project.json", `{not json`)
	if err := CheckSpecFormat(dir, DefaultProfile()); err != nil {
		t.Errorf("undecodable project.json: %v", err)
	}
}

// TestFR3_V1_NoUnitsFileDeclarationNoRefusal: a profile declaring no units
// file has no units file to refuse.
func TestFR3_V1_NoUnitsFileDeclarationNoRefusal(t *testing.T) {
	dir := t.TempDir()
	writeSpecFile(t, dir, "project.json", `{"name":"p","spec_version":1,"modules":[{"id":"000000000001","name":"alpha","path":"alpha"}]}`)
	writeSpecFile(t, dir, "alpha/claims.json", `{"units":[]}`)
	p := DefaultProfile()
	p.UnitsFile = nil
	if err := CheckSpecFormat(dir, p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
