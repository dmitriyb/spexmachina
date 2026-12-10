package author

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
	"github.com/dmitriyb/spexmachina/validator"
)

// unitRenameFixture is test_node_editing.md's N22 tree reduced to what the
// rename scenarios read: the Setup fixture at spec_version 2 with
// alpha/claims.json holding one unit owned by Comp1 and one owned by Comp2
// whose text links Comp1, and arch_comp1.md, arch_comp2.md and test_t1.md
// rewritten as ordered leaves.
type unitRenameFixture struct {
	obligationFixture
	unit1ID, unit2ID string
}

func buildUnitRenameFixture(t *testing.T) unitRenameFixture {
	t.Helper()
	f := buildRenameFixture(t)

	projPath := filepath.Join(f.dir, "project.json")
	data, err := os.ReadFile(projPath)
	if err != nil {
		t.Fatalf("read project.json: %v", err)
	}
	var proj schema.Project
	if err := json.Unmarshal(data, &proj); err != nil {
		t.Fatalf("parse project.json: %v", err)
	}
	v := 2
	proj.SpecVersion = &v
	writeJSON(t, projPath, proj)

	u := unitRenameFixture{
		obligationFixture: f,
		unit1ID:           schema.IdentityHash("alpha", "claim", "a1b2c3d4e5f6"),
		unit2ID:           schema.IdentityHash("alpha", "claim", "0f1e2d3c4b5a"),
	}
	units := map[string]any{"units": []any{
		map[string]any{"id": u.unit1ID, "name": "a1b2c3d4e5f6", "owner": f.comp1ID, "kind": "statement", "text": "This stands alone."},
		map[string]any{"id": u.unit2ID, "name": "0f1e2d3c4b5a", "owner": f.comp2ID, "kind": "statement", "text": "This builds on [[" + f.comp1ID + "|Comp1]]."},
	}}
	writeJSON(t, filepath.Join(f.dir, "alpha", "claims.json"), units)

	alpha := filepath.Join(f.dir, "alpha")
	writeFile(t, filepath.Join(alpha, "arch_comp1.md"), "# Comp1\n\n## Responsibilities\n\n- [["+u.unit1ID+"]]\n\n## Interface\n")
	writeFile(t, filepath.Join(alpha, "arch_comp2.md"), "# Comp2\n\n## Responsibilities\n\n- [["+u.unit2ID+"]]\n\n## Interface\n")
	writeFile(t, filepath.Join(alpha, "test_t1.md"), "# T1\n\n## Setup\n\n## Scenarios\n\n- Describes [["+f.comp1ID+"|Comp1]] and [["+f.comp2ID+"|Comp2]].\n\n## Edge Cases\n")
	return u
}

func renameFixtureErrors(t *testing.T, dir string) []validator.ValidationError {
	t.Helper()
	fsys := os.DirFS(dir)
	var errs []validator.ValidationError
	errs = append(errs, validator.CheckSchemaFS(fsys)...)
	errs = append(errs, validator.CheckIDsFS(fsys)...)
	errs = append(errs, validator.CheckIDDerivationFS(fsys)...)
	errs = append(errs, validator.CheckDAGFS(fsys)...)
	errs = append(errs, validator.CheckLinksFS(fsys)...)
	errs = append(errs, validator.CheckContentPathsFS(fsys)...)
	fmtErrs, _ := validator.CheckFormatFS(fsys)
	errs = append(errs, fmtErrs...)
	return errs
}

// TestN24_RenameRepointsUnitOwnersAndTexts covers N24's last clause and
// arch_node_renamer.md step 3 and 4: renaming a node every unit names as
// owner, or links from its text, repoints the owner and the link target,
// leaves the display text alone, and leaves the tree valid.
func TestN24_RenameRepointsUnitOwnersAndTexts(t *testing.T) {
	f := buildUnitRenameFixture(t)
	if errs := renameFixtureErrors(t, f.dir); len(errs) > 0 {
		t.Fatalf("fixture is not valid before the rename: %+v", errs)
	}

	report, refusals, err := Rename(f.dir, RenameInput{ID: f.comp1ID, NewName: "Core"})
	if err != nil || len(refusals) > 0 || report == nil {
		t.Fatalf("Rename: report=%+v refusals=%+v err=%v", report, refusals, err)
	}
	newID := schema.IdentityHash("alpha", "component", "Core")

	data, err := os.ReadFile(filepath.Join(f.dir, "alpha", "claims.json"))
	if err != nil {
		t.Fatalf("read claims.json: %v", err)
	}
	var doc struct {
		Units []map[string]any `json:"units"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse claims.json: %v", err)
	}
	if len(doc.Units) != 2 {
		t.Fatalf("units = %+v, want two", doc.Units)
	}
	if got := doc.Units[0]["owner"]; got != newID {
		t.Errorf("unit1 owner = %v, want %s", got, newID)
	}
	if got := doc.Units[0]["id"]; got != f.unit1ID {
		t.Errorf("unit1 id = %v, want it unchanged (%s)", got, f.unit1ID)
	}
	if got := doc.Units[1]["owner"]; got != f.comp2ID {
		t.Errorf("unit2 owner = %v, want it unchanged (%s)", got, f.comp2ID)
	}
	wantText := "This builds on [[" + newID + "|Comp1]]."
	if got := doc.Units[1]["text"]; got != wantText {
		t.Errorf("unit2 text = %v, want %q (display text unchanged)", got, wantText)
	}
	if !containsStr(report.Written, "alpha/claims.json") {
		t.Errorf("written = %v, want alpha/claims.json among them", report.Written)
	}

	if _, err := os.Stat(filepath.Join(f.dir, "alpha", "arch_core.md")); err != nil {
		t.Errorf("arch_core.md should exist: %v", err)
	}
	if errs := renameFixtureErrors(t, f.dir); len(errs) > 0 {
		t.Errorf("tree is not valid after the rename: %+v", errs)
	}
}

// TestRename_LeavesUnrelatedUnitsFileUntouched: a units file naming
// nothing about the renamed node is not rewritten.
func TestRename_LeavesUnrelatedUnitsFileUntouched(t *testing.T) {
	f := buildUnitRenameFixture(t)
	path := filepath.Join(f.dir, "alpha", "claims.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read claims.json: %v", err)
	}
	// T1 owns no unit and no unit text names it.
	report, refusals, err := Rename(f.dir, RenameInput{ID: f.t1ID, NewName: "Scenarios"})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("Rename: refusals=%+v err=%v", refusals, err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read claims.json: %v", err)
	}
	if string(before) != string(after) {
		t.Error("claims.json must be byte-identical when no unit names the renamed node")
	}
	if containsStr(report.Written, "alpha/claims.json") {
		t.Errorf("written = %v, claims.json must not be listed", report.Written)
	}
}

// TestN23_RenameRefusesAUnit covers N23's rename clause: a unit is refused
// with the tree untouched, the fix saying a unit's name is a drawn token
// and its text is edited with spex node set.
func TestN23_RenameRefusesAUnit(t *testing.T) {
	f := buildUnitRenameFixture(t)
	before := memFSFromDir(t, f.dir)

	report, refusals, err := Rename(f.dir, RenameInput{ID: f.unit1ID, NewName: "anything"})
	if err != nil {
		t.Fatalf("Rename: unexpected error: %v", err)
	}
	if report != nil {
		t.Fatalf("Rename: want no report on refusal, got %+v", report)
	}
	if len(refusals) != 1 {
		t.Fatalf("Rename: want one refusal, got %+v", refusals)
	}
	fix := refusals[0].Fix
	if !strings.Contains(fix, "drawn token") || !strings.Contains(fix, "spex node set") {
		t.Errorf("fix = %q, want it to say the name is a drawn token and the text is edited with spex node set", fix)
	}
	profile, err := schema.ResolveProfile(f.dir)
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}
	if want := "--type " + profile.UnitTypeName() + " "; !strings.Contains(fix, want) {
		t.Errorf("fix = %q, want it to name the profile's unit type via %q", fix, want)
	}

	after := memFSFromDir(t, f.dir)
	if len(before) != len(after) {
		t.Fatalf("file set changed: %d files before, %d after", len(before), len(after))
	}
	for k, v := range before {
		if string(after[k]) != string(v) {
			t.Errorf("%s changed on a refusal", k)
		}
	}
}
