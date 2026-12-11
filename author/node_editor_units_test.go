package author

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

var hexToken12 = regexp.MustCompile(`^[0-9a-f]{12}$`)

// treeBytes reads every file under dir, for byte-identity assertions.
func treeBytes(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return out
}

func assertTreeUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	if len(before) != len(after) {
		t.Errorf("file count changed: %d -> %d", len(before), len(after))
	}
	for k, v := range before {
		if a, ok := after[k]; !ok || a != v {
			t.Errorf("%s changed by a refused or no-op command", k)
		}
	}
}

type unitsDoc struct {
	Units []map[string]any `json:"units"`
}

func readUnits(t *testing.T, dir, rel string) unitsDoc {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	var d unitsDoc
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return d
}

func addClaim(t *testing.T, dir, owner, text, after string) (string, *WriteReport) {
	t.Helper()
	before := readUnits(t, dir, "alpha/claims.json")
	report, refusals, err := Add(dir, NodeAddInput{
		TypeName: "claim", After: after,
		Fields: map[string]string{"owner": owner, "kind": "statement", "text": text},
	})
	if err != nil {
		t.Fatalf("Add claim: %v", err)
	}
	if len(refusals) > 0 {
		t.Fatalf("Add claim: refused: %+v", refusals)
	}
	after2 := readUnits(t, dir, "alpha/claims.json")
	if len(after2.Units) != len(before.Units)+1 {
		t.Fatalf("units %d -> %d, want one appended", len(before.Units), len(after2.Units))
	}
	return after2.Units[len(after2.Units)-1]["id"].(string), report
}

// TestAuthoringFlow_UnitAddCarriesNoNameAndNoModule pins flow_authoring.md's
// "Into a worker" shape for a unit: the name and the module are empty.
func TestAuthoringFlow_UnitAddCarriesNoNameAndNoModule(t *testing.T) {
	cases := []struct {
		name    string
		input   func(owner string) NodeAddInput
		wantMsg string
	}{
		{"name given", func(owner string) NodeAddInput {
			return NodeAddInput{TypeName: "claim", Name: "chosen",
				Fields: map[string]string{"owner": owner, "kind": "statement", "text": "A statement."}}
		}, "name is a drawn token, not given"},
		{"module given", func(owner string) NodeAddInput {
			return NodeAddInput{TypeName: "claim", Module: "alpha",
				Fields: map[string]string{"owner": owner, "kind": "statement", "text": "A statement."}}
		}, "placed by its owner, not by --module"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := buildUnitRenameFixture(t)
			before := treeBytes(t, f.dir)
			report, refusals, err := Add(f.dir, tc.input(f.comp1ID))
			if err == nil || !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("err = %v, want one containing %q (report %+v, refusals %+v)", err, tc.wantMsg, report, refusals)
			}
			assertTreeUnchanged(t, before, treeBytes(t, f.dir))
		})
	}
}

// TestN22_AddUnitWritesUnitsFileAndOneLeafLine covers N22: each add appends
// one unit with a drawn token whose id is the identity hash, adds exactly one
// unit item to the owner's leaf — at the end, then directly after the first
// new one — changes no other line, and leaves the tree green.
func TestN22_AddUnitWritesUnitsFileAndOneLeafLine(t *testing.T) {
	f := buildUnitRenameFixture(t)
	leafPath := filepath.Join(f.dir, "alpha", "arch_comp1.md")
	leaf0, _ := os.ReadFile(leafPath)

	id1, report := addClaim(t, f.dir, f.comp1ID, "First new statement.", "")
	if !containsStr(report.Written, "alpha/claims.json") || !containsStr(report.Written, "alpha/arch_comp1.md") {
		t.Errorf("written = %v, want claims.json and arch_comp1.md", report.Written)
	}
	units := readUnits(t, f.dir, "alpha/claims.json").Units
	u := units[len(units)-1]
	token, _ := u["name"].(string)
	if !hexToken12.MatchString(token) {
		t.Errorf("name %q is not 12 lowercase hex characters", token)
	}
	if want := schema.IdentityHash("alpha", "claim", token); id1 != want {
		t.Errorf("id = %s, want identity hash %s", id1, want)
	}
	if u["owner"] != f.comp1ID || u["text"] != "First new statement." {
		t.Errorf("entry = %+v", u)
	}

	leaf1, _ := os.ReadFile(leafPath)
	// arch_comp1.md ends on its empty "## Interface" heading: the item goes
	// at the end of the leaf, as exactly one added line.
	wantLeaf1 := string(leaf0) + "- [[" + id1 + "]]\n"
	if n := strings.Count(string(leaf1), "\n") - strings.Count(string(leaf0), "\n"); n != 1 {
		t.Errorf("first add changed %d lines of the leaf, want exactly one", n)
	}
	if len(report.Obligations) != 0 {
		t.Errorf("obligations = %+v, want none", report.Obligations)
	}
	if string(leaf1) != wantLeaf1 {
		t.Errorf("leaf after first add:\n%s\nwant:\n%s", leaf1, wantLeaf1)
	}

	id2, _ := addClaim(t, f.dir, f.comp1ID, "Second new statement.", id1)
	leaf2, _ := os.ReadFile(leafPath)
	wantLeaf2 := strings.Replace(wantLeaf1, "- [["+id1+"]]\n", "- [["+id1+"]]\n- [["+id2+"]]\n", 1)
	if wantLeaf2 == wantLeaf1 {
		t.Fatal("test bug: the second item must differ")
	}
	if string(leaf2) != wantLeaf2 {
		t.Errorf("leaf after second add:\n%s\nwant:\n%s", leaf2, wantLeaf2)
	}

	if errs := renameFixtureErrors(t, f.dir); len(errs) > 0 {
		t.Errorf("tree not green after two adds: %+v", errs)
	}
}

// TestAddUnit_ProjectAndModuleOwnersWriteNoLeaf pins the placement: a module
// owner's unit lands in the module's units file, a project owner's in the
// units file beside project.json, and neither touches a leaf.
func TestAddUnit_ProjectAndModuleOwnersWriteNoLeaf(t *testing.T) {
	f := buildUnitRenameFixture(t)
	writeJSON(t, filepath.Join(f.dir, "claims.json"), map[string]any{"units": []any{}})

	before := treeBytes(t, f.dir)
	var proj schema.Project
	b, _ := os.ReadFile(filepath.Join(f.dir, "project.json"))
	if err := json.Unmarshal(b, &proj); err != nil {
		t.Fatal(err)
	}
	report, refusals, err := Add(f.dir, NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": schema.IdentityHash("project", proj.Name), "text": "A project statement."}})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("project owner: err=%v refusals=%+v", err, refusals)
	}
	if len(report.Written) != 1 || report.Written[0] != "claims.json" {
		t.Errorf("written = %v, want claims.json alone", report.Written)
	}
	after := treeBytes(t, f.dir)
	for k, v := range before {
		if k != "claims.json" && after[k] != v {
			t.Errorf("%s changed", k)
		}
	}

	report, refusals, err = Add(f.dir, NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": f.alphaID(t), "kind": "term", "label": "Widget", "retired": "gadget, gizmo", "text": "What the widget is."}})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("module owner: err=%v refusals=%+v", err, refusals)
	}
	if len(report.Written) != 1 || report.Written[0] != "alpha/claims.json" {
		t.Errorf("written = %v, want alpha/claims.json alone", report.Written)
	}
	u := readUnits(t, f.dir, "alpha/claims.json").Units
	retired, _ := u[len(u)-1]["retired"].([]any)
	if len(retired) != 2 || retired[0] != "gadget" {
		t.Errorf("retired = %v, want the two comma-separated forms", retired)
	}
}

// TestN24_ProjectOwnerFirstUnitNeedsProjectUnitsFile covers N24's project
// half: a unit whose owner is the project, over a tree with no units file
// beside project.json, is refused with the tree untouched and no file created,
// the fix naming the writing of the project's units file first.
func TestN24_ProjectOwnerFirstUnitNeedsProjectUnitsFile(t *testing.T) {
	f := buildUnitRenameFixture(t)
	var proj schema.Project
	b, _ := os.ReadFile(filepath.Join(f.dir, "project.json"))
	if err := json.Unmarshal(b, &proj); err != nil {
		t.Fatal(err)
	}
	before := treeBytes(t, f.dir)
	report, refusals, err := Add(f.dir, NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": schema.IdentityHash("project", proj.Name), "text": "A project statement."}})
	if err != nil || report != nil {
		t.Fatalf("want a refusal, got report=%+v err=%v", report, err)
	}
	if len(refusals) != 1 {
		t.Fatalf("refusals = %+v, want exactly the missing-units-file one", refusals)
	}
	r := refusals[0]
	if r.Path != "claims.json" || !strings.Contains(r.Message, "no units file") ||
		!strings.Contains(r.Fix, "project's units file") || !strings.Contains(r.Fix, "first") {
		t.Errorf("refusal = %+v, want one on claims.json whose fix names writing the project's units file first", r)
	}
	assertTreeUnchanged(t, before, treeBytes(t, f.dir))
	if _, err := os.Stat(filepath.Join(f.dir, "claims.json")); err == nil {
		t.Error("a first project units file was created")
	}
}

// TestN24_ModuleOwnerFirstUnitFixNamesMigration pins the module half of the
// same refusal: no units file in alpha, none created, the fix naming the
// module's migration.
func TestN24_ModuleOwnerFirstUnitFixNamesMigration(t *testing.T) {
	f := buildUnitRenameFixture(t)
	if err := os.Remove(filepath.Join(f.dir, "alpha", "claims.json")); err != nil {
		t.Fatal(err)
	}
	before := treeBytes(t, f.dir)
	_, refusals, err := Add(f.dir, NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": f.comp1ID, "text": "x"}})
	if err != nil || len(refusals) != 1 {
		t.Fatalf("err=%v refusals=%+v, want one refusal", err, refusals)
	}
	if !strings.Contains(refusals[0].Fix, "migrate") {
		t.Errorf("fix = %q, want it to name the module's migration", refusals[0].Fix)
	}
	assertTreeUnchanged(t, before, treeBytes(t, f.dir))
}

func (f unitRenameFixture) alphaID(t *testing.T) string {
	t.Helper()
	var proj schema.Project
	b, _ := os.ReadFile(filepath.Join(f.dir, "project.json"))
	if err := json.Unmarshal(b, &proj); err != nil {
		t.Fatal(err)
	}
	for _, m := range proj.Modules {
		if m.Name == "alpha" {
			return m.ID
		}
	}
	t.Fatal("no alpha module")
	return ""
}

// TestAddUnit_Refusals pins the refusals before any file moves: an owner that
// does not exist, a kind that is not declared, a missing text, a module with
// no units file (the fix naming the migration), --after naming no item, and
// --after for an owner with no ordered leaf.
func TestAddUnit_Refusals(t *testing.T) {
	f := buildUnitRenameFixture(t)

	cases := []struct {
		name    string
		in      NodeAddInput
		wantChk string
	}{
		{"unknown owner", NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": "000000000000", "text": "x"}}, "format"},
		{"undeclared kind", NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": f.comp1ID, "kind": "opinion", "text": "x"}}, "schema"},
		{"missing text", NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": f.comp1ID}}, "schema"},
		{"missing owner", NodeAddInput{TypeName: "claim", Fields: map[string]string{"text": "x"}}, "schema"},
		{"after names no item", NodeAddInput{TypeName: "claim", After: "000000000000", Fields: map[string]string{"owner": f.comp1ID, "text": "x"}}, "node"},
		{"after on module owner", NodeAddInput{TypeName: "claim", After: f.unit1ID, Fields: map[string]string{"owner": f.alphaID(t), "text": "x"}}, "node"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			before := treeBytes(t, f.dir)
			report, refusals, err := Add(f.dir, tt.in)
			if err != nil || report != nil {
				t.Fatalf("want a refusal, got report=%+v err=%v", report, err)
			}
			found := false
			for _, r := range refusals {
				found = found || r.Check == tt.wantChk
			}
			if !found {
				t.Fatalf("refusals = %+v, want a %q entry", refusals, tt.wantChk)
			}
			for _, r := range refusals {
				if r.Fix == "" {
					t.Errorf("refusal without a fix: %+v", r)
				}
			}
			assertTreeUnchanged(t, before, treeBytes(t, f.dir))
		})
	}

	t.Run("name given", func(t *testing.T) {
		_, _, err := Add(f.dir, NodeAddInput{TypeName: "claim", Name: "x", Fields: map[string]string{"owner": f.comp1ID, "text": "x"}})
		if err == nil {
			t.Error("a unit's name is drawn, never given: want an input error")
		}
	})
}

// TestN24_FirstUnitNeedsAMigratedModule covers N24's second clause: a module
// without a units file refuses the add, creates no units file, and the fix
// names the migration.
func TestN24_FirstUnitNeedsAMigratedModule(t *testing.T) {
	f := buildRenameFixture(t)
	projPath := filepath.Join(f.dir, "project.json")
	data, _ := os.ReadFile(projPath)
	var proj schema.Project
	if err := json.Unmarshal(data, &proj); err != nil {
		t.Fatal(err)
	}
	v := 2
	proj.SpecVersion = &v
	writeJSON(t, projPath, proj)

	before := treeBytes(t, f.dir)
	report, refusals, err := Add(f.dir, NodeAddInput{TypeName: "claim", Fields: map[string]string{"owner": f.comp1ID, "text": "x"}})
	if err != nil || report != nil || len(refusals) != 1 {
		t.Fatalf("want one refusal, got report=%+v refusals=%+v err=%v", report, refusals, err)
	}
	if !strings.Contains(refusals[0].Fix, "migrat") {
		t.Errorf("fix = %q, want the migration named", refusals[0].Fix)
	}
	after := treeBytes(t, f.dir)
	assertTreeUnchanged(t, before, after)
	if _, ok := after["alpha/claims.json"]; ok {
		t.Error("no units file may be created")
	}
}

// TestN23_LinkedUnitIsNotRemovedAndTextIsSet covers N23's removal and set
// clauses: another leaf's item refuses the removal naming file and line, set
// rewrites only the unit's text and keeps its id, and once the item is gone
// the removal deletes the entry and its owner-leaf line and nothing else.
func TestN23_LinkedUnitIsNotRemovedAndTextIsSet(t *testing.T) {
	f := buildUnitRenameFixture(t)
	id1, _ := addClaim(t, f.dir, f.comp1ID, "First new statement.", "")
	id2, _ := addClaim(t, f.dir, f.comp1ID, "Second new statement.", id1)

	t1 := filepath.Join(f.dir, "alpha", "test_t1.md")
	t1Before, _ := os.ReadFile(t1)
	withItem := strings.Replace(string(t1Before), "\n## Edge Cases", "- [["+id1+"]]\n\n## Edge Cases", 1)
	writeFile(t, t1, withItem)
	if errs := renameFixtureErrors(t, f.dir); len(errs) > 0 {
		t.Fatalf("fixture not green: %+v", errs)
	}

	before := treeBytes(t, f.dir)
	report, refusals, err := Remove(f.dir, NodeRemoveInput{ID: id1})
	if err != nil || report != nil || len(refusals) == 0 {
		t.Fatalf("want refusal, got report=%+v refusals=%+v err=%v", report, refusals, err)
	}
	named := false
	for _, r := range refusals {
		if strings.Contains(r.Message, "test_t1.md") && strings.Contains(r.Message, "line") {
			named = true
			if !strings.Contains(r.Fix, "first") {
				t.Errorf("fix = %q, want removing that item first", r.Fix)
			}
		}
	}
	if !named {
		t.Errorf("no refusal names test_t1.md and a line: %+v", refusals)
	}
	assertTreeUnchanged(t, before, treeBytes(t, f.dir))

	report, refusals, err = Set(f.dir, NodeSetInput{ID: id1, Fields: map[string]string{"text": "Reworded."}})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("set text: refusals=%+v err=%v", refusals, err)
	}
	if len(report.Written) != 1 || report.Written[0] != "alpha/claims.json" {
		t.Errorf("written = %v, want claims.json alone", report.Written)
	}
	for _, u := range readUnits(t, f.dir, "alpha/claims.json").Units {
		if u["id"] == id1 && (u["text"] != "Reworded." || u["owner"] != f.comp1ID) {
			t.Errorf("unit after set = %+v", u)
		}
	}

	// A no-op set says so.
	report, _, _ = Set(f.dir, NodeSetInput{ID: id1, Fields: map[string]string{"text": "Reworded."}})
	if len(report.Written) != 0 {
		t.Errorf("setting the current value wrote %v", report.Written)
	}

	// Once T1's item is removed, the removal goes through.
	writeFile(t, t1, string(t1Before))
	before = treeBytes(t, f.dir)
	report, refusals, err = Remove(f.dir, NodeRemoveInput{ID: id1})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("remove: refusals=%+v err=%v", refusals, err)
	}
	after := treeBytes(t, f.dir)
	if after["alpha/arch_comp1.md"] != strings.Replace(before["alpha/arch_comp1.md"], "- [["+id1+"]]\n", "", 1) {
		t.Errorf("arch_comp1.md = %q, want only the unit's line gone", after["alpha/arch_comp1.md"])
	}
	for _, u := range readUnits(t, f.dir, "alpha/claims.json").Units {
		if u["id"] == id1 {
			t.Error("unit entry still present")
		}
	}
	if !strings.Contains(after["alpha/arch_comp1.md"], id2) {
		t.Error("the other new unit's line must survive")
	}
	for k, v := range before {
		if k != "alpha/claims.json" && k != "alpha/arch_comp1.md" && after[k] != v {
			t.Errorf("%s changed", k)
		}
	}
	if errs := renameFixtureErrors(t, f.dir); len(errs) > 0 {
		t.Errorf("tree not green after removal: %+v", errs)
	}
}

// TestRemoveUnit_ForceListsDangling covers the forced path of a linked unit:
// the removal proceeds and the findings it leaves are printed as obligations.
func TestRemoveUnit_ForceListsDangling(t *testing.T) {
	f := buildUnitRenameFixture(t)
	t1 := filepath.Join(f.dir, "alpha", "test_t1.md")
	t1Before, _ := os.ReadFile(t1)
	writeFile(t, t1, strings.Replace(string(t1Before), "\n## Edge Cases", "- [["+f.unit1ID+"]]\n\n## Edge Cases", 1))

	report, refusals, err := Remove(f.dir, NodeRemoveInput{ID: f.unit1ID, Force: true})
	if err != nil || len(refusals) > 0 {
		t.Fatalf("forced remove: refusals=%+v err=%v", refusals, err)
	}
	found := false
	for _, o := range report.Obligations {
		if strings.Contains(o.Message, "test_t1.md") {
			found = true
		}
	}
	if !found {
		t.Errorf("obligations = %+v, want the dangling item in test_t1.md", report.Obligations)
	}
}

// TestN24_RemovingAnOwnerOfUnitsIsRefused covers N24's removal clause: the
// refusal lists each unit the node owns by its units file, beside the
// inbound references.
func TestN24_RemovingAnOwnerOfUnitsIsRefused(t *testing.T) {
	f := buildUnitRenameFixture(t)
	before := treeBytes(t, f.dir)
	report, refusals, err := Remove(f.dir, NodeRemoveInput{ID: f.comp1ID})
	if err != nil || report != nil || len(refusals) == 0 {
		t.Fatalf("want refusal, got report=%+v refusals=%+v err=%v", report, refusals, err)
	}
	listed := false
	for _, r := range refusals {
		if strings.Contains(r.Path, "alpha/claims.json") && strings.Contains(r.Message+r.Path, f.unit1ID) {
			listed = true
		}
	}
	if !listed {
		t.Errorf("no refusal lists unit %s by alpha/claims.json: %+v", f.unit1ID, refusals)
	}
	assertTreeUnchanged(t, before, treeBytes(t, f.dir))
}

// TestSetUnit_OwnershipRefusals pins the unit-specific owners of a unit's
// name and owner: neither is set by node set, and each fix says why.
func TestSetUnit_OwnershipRefusals(t *testing.T) {
	f := buildUnitRenameFixture(t)
	for field, want := range map[string]string{"name": "drawn token", "owner": "spex node add"} {
		before := treeBytes(t, f.dir)
		report, refusals, err := Set(f.dir, NodeSetInput{ID: f.unit1ID, Fields: map[string]string{field: "x"}})
		if err != nil || report != nil || len(refusals) != 1 {
			t.Fatalf("%s: want one refusal, got report=%+v refusals=%+v err=%v", field, report, refusals, err)
		}
		if !strings.Contains(refusals[0].Fix, want) {
			t.Errorf("%s: fix = %q, want %q", field, refusals[0].Fix, want)
		}
		assertTreeUnchanged(t, before, treeBytes(t, f.dir))
	}
	// An optional field unset on a unit goes, a required one is refused.
	if _, refusals, err := Set(f.dir, NodeSetInput{ID: f.unit1ID, Unset: []string{"text"}}); err != nil || len(refusals) == 0 {
		t.Errorf("unset text: want a schema refusal, got refusals=%+v err=%v", refusals, err)
	}
	if _, refusals, err := Set(f.dir, NodeSetInput{ID: f.unit1ID, Unset: []string{"kind"}}); err != nil || len(refusals) > 0 {
		t.Errorf("unset kind: refusals=%+v err=%v", refusals, err)
	}
}

func TestInsertUnitItem(t *testing.T) {
	leaf := []byte("# A\n\n## S\n\n- [[111111111111]]\n- [[222222222222]]\n")
	got, _ := insertUnitItem(leaf, "a.md", "333333333333", "111111111111")
	if want := "# A\n\n## S\n\n- [[111111111111]]\n- [[333333333333]]\n- [[222222222222]]\n"; string(got) != want {
		t.Errorf("after first = %q", got)
	}
	got, _ = insertUnitItem(leaf, "a.md", "333333333333", "")
	if want := "# A\n\n## S\n\n- [[111111111111]]\n- [[222222222222]]\n- [[333333333333]]\n"; string(got) != want {
		t.Errorf("append = %q", got)
	}
	if _, refusal := insertUnitItem(leaf, "a.md", "333333333333", "999999999999"); refusal == nil || refusal.Fix == "" {
		t.Errorf("after naming no item: want a refusal with a fix, got %+v", refusal)
	}
	// A leaf ending on a heading gains the item as the one added line.
	got, _ = insertUnitItem([]byte("# A\n\n## Interface\n"), "a.md", "333333333333", "")
	if want := "# A\n\n## Interface\n- [[333333333333]]\n"; string(got) != want {
		t.Errorf("after heading = %q", got)
	}
	// Trailing blank lines stay where they were.
	got, _ = insertUnitItem([]byte("# A\n\n- [[111111111111]]\n\n"), "a.md", "333333333333", "")
	if want := "# A\n\n- [[111111111111]]\n- [[333333333333]]\n\n"; string(got) != want {
		t.Errorf("trailing blanks = %q", got)
	}
}

func TestRemoveUnitItem(t *testing.T) {
	got, removed := removeUnitItem([]byte("- [[111111111111]]\n- [[222222222222]]\n"), "111111111111")
	if !removed || string(got) != "- [[222222222222]]\n" {
		t.Errorf("got %q removed=%v", got, removed)
	}
	if _, removed := removeUnitItem([]byte("- [[222222222222]]\n"), "111111111111"); removed {
		t.Error("nothing to remove")
	}
}

func TestDrawToken(t *testing.T) {
	tok, err := drawToken(bytes.NewReader([]byte{0xab, 0xcd, 0xef, 0x01, 0x23, 0x45}))
	if err != nil || tok != "abcdef012345" {
		t.Errorf("token = %q err=%v", tok, err)
	}
	if _, err := drawToken(bytes.NewReader([]byte{1})); err == nil {
		t.Error("short entropy must be an error")
	}
}
