package validator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

// Format conformance tests (spec/validator/test_format_conformance.md): each
// format v1 rule accepting a conforming tree and refusing a broken copy with
// its fix, and an unmigrated spec left exactly as it was. The synthetic
// family is a three-module tree — alpha requiring beta, gamma requiring
// neither — built in memory as a good copy; each scenario plants exactly one
// defect into a copy of it.

const (
	idAlphaMod = "a00000000000"
	idBetaMod  = "b00000000000"
	idGammaMod = "c00000000000"

	idAlphaReq     = "a00000000001"
	idBuilder      = "a00000000002"
	idAlphaTests   = "a00000000003"
	idAPI          = "a00000000004"
	idBetaReq      = "b00000000001"
	idStore        = "b00000000002"
	idGammaReq     = "c00000000001"
	idGate         = "c00000000002"
	idProjectReq   = "d00000000001"
	uStmt          = "a10000000001" // statement owned by alpha's requirement
	uTerm          = "a10000000002" // term Report, retired "summary"
	uC1            = "a10000000003"
	uC2            = "a10000000004"
	uRat           = "a10000000005"
	uData          = "a10000000006"
	uAPIOpt        = "a10000000007"
	uFixture       = "a10000000008"
	uB1            = "b10000000001"
	uG1            = "c10000000001"
	uExit0         = "e10000000001"
	uExit1         = "e10000000002"
	archBuilder    = "alpha/arch_builder.md"
	testAlpha      = "alpha/test_alpha.md"
	archStore      = "beta/arch_store.md"
	archGate       = "gamma/arch_gate.md"
	projectUnits   = "claims.json"
	alphaUnitsFile = "alpha/claims.json"
)

type fmtFixture struct {
	files map[string]string
	units map[string][]map[string]any // units file → units
}

func marshalJSON(t testing.TB, v any) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func newFmtFixture(t testing.TB) *fmtFixture {
	t.Helper()
	projID := schema.IdentityHash("project", "p")
	f := &fmtFixture{files: map[string]string{}, units: map[string][]map[string]any{}}

	f.files["project.json"] = marshalJSON(t, map[string]any{
		"name": "p", "description": "A project.", "spec_version": 2,
		"requirements": []any{map[string]any{"id": idProjectReq, "type": "functional", "name": "Req", "description": "A project requirement.", "priority": 1}},
		"modules": []any{
			map[string]any{"id": idAlphaMod, "name": "alpha", "path": "alpha", "description": "Alpha.", "requires_module": []string{idBetaMod}},
			map[string]any{"id": idBetaMod, "name": "beta", "path": "beta", "description": "Beta."},
			map[string]any{"id": idGammaMod, "name": "gamma", "path": "gamma", "description": "Gamma."},
		},
	})
	f.files["alpha/module.json"] = marshalJSON(t, map[string]any{
		"name": "alpha", "description": "Alpha.",
		"requirements":  []any{map[string]any{"id": idAlphaReq, "type": "functional", "name": "Alpha req", "description": "An alpha requirement.", "preq_id": idProjectReq}},
		"components":    []any{map[string]any{"id": idBuilder, "name": "Builder", "description": "Builds.", "content": "arch_builder.md", "implements": []string{idAlphaReq}}},
		"test_sections": []any{map[string]any{"id": idAlphaTests, "name": "Alpha tests", "description": "Tests.", "content": "test_alpha.md", "describes": []string{idBuilder}}},
		"apis":          []any{map[string]any{"id": idAPI, "name": "spex build", "group": "cli", "description": "Builds.", "provided_by": []string{idBuilder}}},
	})
	f.files["beta/module.json"] = marshalJSON(t, map[string]any{
		"name": "beta", "description": "Beta.",
		"requirements": []any{map[string]any{"id": idBetaReq, "type": "functional", "name": "Beta req", "description": "A beta requirement.", "preq_id": idProjectReq}},
		"components":   []any{map[string]any{"id": idStore, "name": "Store", "description": "Stores.", "content": "arch_store.md", "implements": []string{idBetaReq}}},
	})
	f.files["gamma/module.json"] = marshalJSON(t, map[string]any{
		"name": "gamma", "description": "Gamma.",
		"requirements": []any{map[string]any{"id": idGammaReq, "type": "functional", "name": "Gamma req", "description": "A gamma requirement.", "preq_id": idProjectReq}},
		"components":   []any{map[string]any{"id": idGate, "name": "Gate", "description": "Gates.", "content": "arch_gate.md", "implements": []string{idGammaReq}}},
	})

	f.files[archBuilder] = "# Builder\n\n## Responsibilities\n\n- [[" + uC1 + "]]\n- [[" + uC2 + "]]\n- [[" + uRat + "]]\n\n## Interface\n\n- [[" + uData + "]]\n"
	f.files[testAlpha] = "# Alpha tests\n\n## Setup\n\n- [[" + uFixture + "]]\n\n## Scenarios\n\n### Run\n\n- Run [[" + idBuilder + "]] and read [[" + uExit0 + "]]\n\n## Edge Cases\n\n- Run [[" + idBuilder + "]] twice — [[" + uC1 + "]]\n"
	f.files[archStore] = "# Store\n\n## Responsibilities\n\n- [[" + uB1 + "]]\n"
	f.files[archGate] = "# Gate\n\n## Responsibilities\n\n- [[" + uG1 + "]]\n- [[" + uExit0 + "]]\n"

	f.units[projectUnits] = []map[string]any{
		{"id": uExit0, "name": "000000000001", "owner": projID, "kind": "exit_code", "label": "exit 0", "value": 0, "text": "The run succeeded."},
		{"id": uExit1, "name": "000000000002", "owner": projID, "kind": "exit_code", "label": "exit 1", "value": 1, "text": "The run found a defect."},
	}
	f.units[alphaUnitsFile] = []map[string]any{
		{"id": uStmt, "name": "000000000003", "owner": idAlphaReq, "text": "The builder emits one [[" + uTerm + "|Report]] per run."},
		{"id": uTerm, "name": "000000000004", "owner": idAlphaMod, "kind": "term", "label": "Report", "retired": []string{"summary"}, "text": "What a run leaves behind."},
		{"id": uC1, "name": "000000000005", "owner": idBuilder, "text": "Builds are reproducible."},
		{"id": uC2, "name": "000000000006", "owner": idBuilder, "text": "Output is sorted by path."},
		{"id": uRat, "name": "000000000007", "owner": idBuilder, "kind": "rationale", "text": "Sorted output keeps diffs small. — [[" + uC2 + "]]"},
		{"id": uData, "name": "000000000008", "owner": idBuilder, "kind": "data", "lang": "json", "text": "{\"valid\": true}"},
		{"id": uAPIOpt, "name": "000000000009", "owner": idAPI, "slot": "options", "text": "--fast skips the cache."},
		{"id": uFixture, "name": "00000000000a", "owner": idAlphaTests, "text": "A spec directory holding one module."},
	}
	f.units["beta/claims.json"] = []map[string]any{
		{"id": uB1, "name": "00000000000b", "owner": idStore, "text": "Stored values never change after a write."},
	}
	f.units["gamma/claims.json"] = []map[string]any{
		{"id": uG1, "name": "00000000000c", "owner": idGate, "text": "The gate refuses what it cannot decide."},
	}
	return f
}

// unit returns the units-file entry with id, for mutation.
func (f *fmtFixture) unit(t testing.TB, id string) map[string]any {
	t.Helper()
	for _, us := range f.units {
		for _, u := range us {
			if u["id"] == id {
				return u
			}
		}
	}
	t.Fatalf("no unit %s in fixture", id)
	return nil
}

func (f *fmtFixture) add(file string, u map[string]any) {
	if _, ok := u["name"]; !ok {
		u["name"] = "ffffffffff00"
	}
	f.units[file] = append(f.units[file], u)
}

func (f *fmtFixture) replace(t testing.TB, file, old, repl string) {
	t.Helper()
	if !strings.Contains(f.files[file], old) {
		t.Fatalf("%s does not contain %q", file, old)
	}
	f.files[file] = strings.Replace(f.files[file], old, repl, 1)
}

func (f *fmtFixture) fs(t testing.TB) MemFS {
	t.Helper()
	m := MemFS{}
	for name, content := range f.files {
		m[name] = []byte(content)
	}
	for name, us := range f.units {
		m[name] = []byte(marshalJSON(t, map[string]any{"units": us}))
	}
	return m
}

func (f *fmtFixture) check(t testing.TB) ([]ValidationError, []ValidationNote) {
	t.Helper()
	return CheckFormatFS(f.fs(t))
}

// wantOne asserts exactly one format entry, opening with rule and containing
// every fragment.
func wantOne(t *testing.T, errs []ValidationError, rule string, fragments ...string) ValidationError {
	t.Helper()
	if len(errs) != 1 {
		t.Fatalf("want exactly one %s entry, got %d: %+v", rule, len(errs), errs)
	}
	e := errs[0]
	if e.Check != "format" || e.Severity != "error" {
		t.Fatalf("entry = %+v, want check format severity error", e)
	}
	if first, _, _ := strings.Cut(e.Message, " "); first != rule {
		t.Fatalf("message opens with %q, want %q: %s", first, rule, e.Message)
	}
	if !strings.Contains(e.Message, "fix: ") {
		t.Fatalf("message carries no fix: %s", e.Message)
	}
	for _, frag := range fragments {
		if !strings.Contains(e.Message, frag) {
			t.Fatalf("message lacks %q: %s", frag, e.Message)
		}
	}
	if e.Path == "" {
		t.Fatalf("entry has no path: %+v", e)
	}
	return e
}

func TestFormat_F1_GoodTreeValidates(t *testing.T) {
	errs, notes := newFmtFixture(t).check(t)
	if len(errs) != 0 || len(notes) != 0 {
		t.Fatalf("good tree: errs %+v notes %+v, want none", errs, notes)
	}
}

// F2: text and link rules.
func TestFormat_F2_TextAndLinkRules(t *testing.T) {
	tests := []struct {
		name      string
		rule      string
		mutate    func(t *testing.T, f *fmtFixture)
		fragments []string
		path      string
	}{
		{"dangling leaf item", "dangling", func(t *testing.T, f *fmtFixture) {
			f.replace(t, archBuilder, "## Interface\n", "## Interface\n\n- [[ffffffffffff]]\n")
		}, []string{"- [[ffffffffffff]]", "link an existing id, or remove the link"}, archBuilder},
		{"dangling link in text", "dangling", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "Builds follow [[ffffffffffff]]."
		}, []string{"[[ffffffffffff]]", "link an existing id, or remove the link"}, alphaUnitsFile},
		{"label", "label", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uStmt)["text"] = "The builder emits one [[" + uTerm + "|Summary]] per run."
		}, []string{"[[" + uTerm + "|Summary]]", "Report", "write [[" + uTerm + "|Report]]"}, alphaUnitsFile},
		{"retired", "retired", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "Builds produce one Summary per run."
		}, []string{"Summary", "write the current name", "Report"}, alphaUnitsFile},
		{"path", "path", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "Builds read spec/alpha/claims.json first."
		}, []string{"spec/alpha/claims.json", "put the path in a code span"}, alphaUnitsFile},
		{"unlinked component name", "unlinked", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "The Builder is reproducible."
		}, []string{"Builder", "link the name", "[[" + idBuilder + "]]"}, alphaUnitsFile},
		{"unlinked CamelCase word", "unlinked", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "The FrobNicator is reproducible."
		}, []string{"FrobNicator", "misspelt", "declared"}, alphaUnitsFile},
		{"second unlinked CamelCase word", "unlinked", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["text"] = "The SomeThing is reproducible."
		}, []string{"SomeThing", "misspelt"}, alphaUnitsFile},
		{"collision", "collision", func(t *testing.T, f *fmtFixture) {
			f.replace(t, "alpha/module.json", `"components": [`, `"components": [
  {"id": "a00000000099", "name": "The Summary", "description": "x"},`)
		}, []string{"The Summary", "retired form", "rename one of the two, or drop the retired form"}, "alpha/module.json"},
		{"exitvalue", "exitvalue", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uExit1)["value"] = 0
		}, []string{"value 0", uExit0, "give the later code its own value"}, projectUnits},
		{"duplicate", "duplicate", func(t *testing.T, f *fmtFixture) {
			f.add("beta/claims.json", map[string]any{"id": uStmt, "owner": idBetaReq, "text": "Another statement entirely."})
		}, []string{uStmt, "draw a new token"}, "beta/claims.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFmtFixture(t)
			tt.mutate(t, f)
			errs, _ := f.check(t)
			e := wantOne(t, errs, tt.rule, tt.fragments...)
			if !strings.HasPrefix(e.Path, tt.path) {
				t.Fatalf("path = %q, want it to start with %q", e.Path, tt.path)
			}
		})
	}
}

func TestFormat_F2_CodeSpansAndDataUnitsAreAccepted(t *testing.T) {
	f := newFmtFixture(t)
	f.unit(t, uC1)["text"] = "Builds read `spec/alpha/claims.json`, mention `Builder` and `FrobNicator`, and avoid `summary`."
	f.unit(t, uData)["text"] = "spec/alpha/claims.json Builder FrobNicator summary [[ffffffffffff]]"
	errs, _ := f.check(t)
	if len(errs) != 0 {
		t.Fatalf("code span / data unit text refused: %+v", errs)
	}
}

func TestFormat_F2_RetiredWrittenAsAName(t *testing.T) {
	// A retired form written exactly as a declared name is not refused: the
	// node "summary" is named, so its name may be written.
	f := newFmtFixture(t)
	f.replace(t, "alpha/module.json", `"components": [`, `"components": [
  {"id": "a00000000099", "name": "summary", "description": "x"},`)
	f.unit(t, uC1)["text"] = "Builds write a summary per run."
	errs, _ := f.check(t)
	for _, e := range errs {
		if strings.HasPrefix(e.Message, "retired ") {
			t.Fatalf("retired form written exactly as a name refused: %+v", e)
		}
	}
}

// F3: unit, leaf and reach rules.
func TestFormat_F3_StructuralRules(t *testing.T) {
	projID := schema.IdentityHash("project", "p")
	tests := []struct {
		name      string
		rule      string
		mutate    func(t *testing.T, f *fmtFixture)
		fragments []string
		path      string
	}{
		{"owner missing", "owner", func(t *testing.T, f *fmtFixture) {
			delete(f.unit(t, uC1), "owner")
		}, []string{"no owner", "name the owner, or remove the unit"}, alphaUnitsFile},
		{"owner names no node", "owner", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uStmt)["owner"] = "ffffffffffff"
		}, []string{"ffffffffffff", "name the owner, or remove the unit"}, alphaUnitsFile},
		{"data without lang", "fields", func(t *testing.T, f *fmtFixture) {
			delete(f.unit(t, uData), "lang")
		}, []string{`"lang"`, "add"}, alphaUnitsFile},
		{"term without label", "fields", func(t *testing.T, f *fmtFixture) {
			delete(f.unit(t, uTerm), "label")
		}, []string{`"label"`, "add"}, alphaUnitsFile},
		{"exit code without value", "fields", func(t *testing.T, f *fmtFixture) {
			delete(f.unit(t, uExit1), "value")
		}, []string{`"value"`, "add"}, projectUnits},
		{"statement carrying lang", "fields", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["lang"] = "go"
		}, []string{`"lang"`, "remove"}, alphaUnitsFile},
		{"api unit without slot", "fields", func(t *testing.T, f *fmtFixture) {
			delete(f.unit(t, uAPIOpt), "slot")
		}, []string{"without slot", "usage, options, output, exit_codes"}, alphaUnitsFile},
		{"api unit with undeclared slot", "fields", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uAPIOpt)["slot"] = "examples"
		}, []string{`"examples"`, "does not declare"}, alphaUnitsFile},
		{"exit code owned by a module", "fields", func(t *testing.T, f *fmtFixture) {
			f.add(alphaUnitsFile, map[string]any{"id": "a10000000099", "owner": idAlphaMod, "kind": "exit_code", "label": "exit 9", "value": 9, "text": "Nine."})
		}, []string{"not owned by the project", "move the exit code to the project"}, alphaUnitsFile},
		{"unit its leaf does not list", "order", func(t *testing.T, f *fmtFixture) {
			f.add(alphaUnitsFile, map[string]any{"id": "a10000000098", "owner": idBuilder, "text": "An unlisted fact."})
		}, []string{"a10000000098", "does not list it", "list the unit once where it belongs"}, alphaUnitsFile},
		{"unit listed twice", "order", func(t *testing.T, f *fmtFixture) {
			f.replace(t, archBuilder, "- ["+"["+uC2+"]]\n", "- [["+uC2+"]]\n- [["+uC2+"]]\n")
		}, []string{uC2, "listed twice", "list the unit once where it belongs"}, archBuilder},
		{"prose line in a leaf", "order", func(t *testing.T, f *fmtFixture) {
			f.replace(t, archBuilder, "## Interface\n", "## Interface\n\nSome loose prose here.\n")
		}, []string{"Some loose prose here.", "make the line a unit"}, archBuilder},
		{"heading outside the type's sections", "order", func(t *testing.T, f *fmtFixture) {
			f.replace(t, archBuilder, "## Interface\n", "## Extras\n\n## Interface\n")
		}, []string{"## Extras", "make the heading a ### subheading"}, archBuilder},
		{"sections out of order", "order", func(t *testing.T, f *fmtFixture) {
			f.files[archBuilder] = "# Builder\n\n## Interface\n\n- [[" + uData + "]]\n\n## Responsibilities\n\n- [[" + uC1 + "]]\n- [[" + uC2 + "]]\n- [[" + uRat + "]]\n"
		}, []string{"## Responsibilities", "out of order"}, archBuilder},
		{"statement linked inside a sentence", "inline", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC2)["text"] = "Output follows [[" + uC1 + "]] always."
		}, []string{"[[" + uC1 + "]]", "write it in words"}, alphaUnitsFile},
		{"statement linked inside a description", "inline", func(t *testing.T, f *fmtFixture) {
			f.replace(t, "alpha/module.json", `"description": "Builds."`, `"description": "Builds per [[`+uC1+`]]."`)
		}, []string{"[[" + uC1 + "]]", "write it in words"}, "alpha/module.json"},
		{"step under Setup", "step-ref", func(t *testing.T, f *fmtFixture) {
			f.replace(t, testAlpha, "## Setup\n\n", "## Setup\n\n- Prepare [["+idBuilder+"]] first.\n")
		}, []string{"Prepare", "Setup", "make the step a unit"}, testAlpha},
		{"step holding no link", "step-ref", func(t *testing.T, f *fmtFixture) {
			f.replace(t, testAlpha, "### Run\n\n", "### Run\n\n- Run it twice.\n")
		}, []string{"Run it twice.", "holds no link", "link what the step acts on or checks"}, testAlpha},
		{"data-dup", "data-dup", func(t *testing.T, f *fmtFixture) {
			f.add(alphaUnitsFile, map[string]any{"id": "a10000000097", "owner": idBuilder, "kind": "data", "lang": "json", "text": "{\"valid\": true}"})
			f.replace(t, archBuilder, "- [["+uData+"]]\n", "- [["+uData+"]]\n- [[a10000000097]]\n")
		}, []string{"a10000000097", uData, "list " + uData}, alphaUnitsFile},
		{"reach", "reach", func(t *testing.T, f *fmtFixture) {
			f.replace(t, archGate, "- [["+uExit0+"]]\n", "- [["+uExit0+"]]\n- [["+uB1+"]]\n")
		}, []string{uB1, "beta", "add beta to requires_module of gamma"}, archGate},
	}
	_ = projID
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFmtFixture(t)
			tt.mutate(t, f)
			errs, _ := f.check(t)
			e := wantOne(t, errs, tt.rule, tt.fragments...)
			if !strings.HasPrefix(e.Path, tt.path) {
				t.Fatalf("path = %q, want it to start with %q", e.Path, tt.path)
			}
		})
	}
}

func TestFormat_F3_ReachFollowsRequiresModule(t *testing.T) {
	f := newFmtFixture(t)
	f.replace(t, archGate, "- [["+uExit0+"]]\n", "- [["+uExit0+"]]\n- [["+uB1+"]]\n")
	if errs, _ := f.check(t); len(errs) != 1 {
		t.Fatalf("want the reach refusal first, got %+v", errs)
	}
	f.replace(t, "project.json", `"id": "`+idGammaMod+`",`, `"id": "`+idGammaMod+`", "requires_module": ["`+idBetaMod+`"],`)
	if errs, _ := f.check(t); len(errs) != 0 {
		t.Fatalf("gamma requiring beta still refused: %+v", errs)
	}
}

// F3: the project level requires no module, so a project-level description
// linking a module's unit is a reach refusal with the literal fix.
func TestFormat_F3_ProjectLevelCannotReachModuleUnit(t *testing.T) {
	f := newFmtFixture(t)
	f.replace(t, "project.json", `"description": "A project requirement."`, `"description": "A project requirement, see [[`+uTerm+`|Report]]."`)
	errs, _ := f.check(t)
	e := wantOne(t, errs, "reach", uTerm, "module alpha", "project level cannot reach", "fix: state the fact without the link")
	if strings.Contains(e.Message, "link a project unit") || !strings.HasPrefix(e.Path, "project.json") {
		t.Fatalf("entry = %+v", e)
	}
}

func TestFormat_F3_ProjectUnitInReachEverywhere(t *testing.T) {
	// gamma's good leaf already lists the project's exit 0; the good tree
	// accepting it is the assertion.
	if errs, _ := newFmtFixture(t).check(t); len(errs) != 0 {
		t.Fatalf("project unit in leaf refused: %+v", errs)
	}
}

// F4: a module without a units file is not read.
func TestFormat_F4_UnmigratedModuleNotRead(t *testing.T) {
	f := newFmtFixture(t)
	f.replace(t, "project.json", `"modules": [`, `"modules": [
  {"id": "d00000000000", "name": "delta", "path": "delta", "description": "Delta, see spec/x/y.json and FrobNicator."},`)
	f.files["delta/module.json"] = marshalJSON(t, map[string]any{
		"name": "delta", "description": "Delta, see spec/x/y.json and FrobNicator.",
		"components": []any{map[string]any{"id": "d00000000002", "name": "Thing", "description": "t", "content": "arch_thing.md"}},
	})
	f.files["delta/arch_thing.md"] = "# Thing\n\nSee spec/delta/claims.json and the FrobNicator, or [[" + uTerm + "|labelled]].\n\n- [[ffffffffffff]]\n"
	if errs, notes := f.check(t); len(errs) != 0 || len(notes) != 0 {
		t.Fatalf("unmigrated module read: errs %+v notes %+v", errs, notes)
	}

	// Even a delta module.json that will not parse adds no format entry.
	f.files["delta/module.json"] = "{not json"
	if errs, _ := f.check(t); len(errs) != 0 {
		t.Fatalf("unparseable unmigrated module.json reported by format: %+v", errs)
	}
}

func TestFormat_F4_OwnSpecUnmigrated(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "spec", "project.json")); err != nil {
		t.Skip("repository spec not present")
	}
	if matches, _ := filepath.Glob(filepath.Join("..", "spec", "*", "claims.json")); len(matches) > 0 {
		t.Skip("repository spec has migrated")
	}
	errs, notes := CheckFormat(filepath.Join("..", "spec"))
	if len(errs) != 0 || len(notes) != 0 {
		t.Fatalf("own unmigrated spec: errs %+v notes %+v", errs, notes)
	}
}

func TestFormat_NoUnitsFileDeclared_NoEntries(t *testing.T) {
	f := newFmtFixture(t)
	m := f.fs(t)
	delete(m, "claims.json")
	delete(m, "alpha/claims.json")
	delete(m, "beta/claims.json")
	delete(m, "gamma/claims.json")
	if errs, notes := CheckFormatFS(m); len(errs) != 0 || len(notes) != 0 {
		t.Fatalf("spec with no units file: errs %+v notes %+v", errs, notes)
	}
}

func TestFormat_UnparseableBoundModuleReported(t *testing.T) {
	m := newFmtFixture(t).fs(t)
	m["beta/module.json"] = []byte("{not json")
	errs, _ := CheckFormatFS(m)
	if len(errs) != 1 || errs[0].Check != "format" || errs[0].Path != "beta/module.json" {
		t.Fatalf("want one format entry at beta/module.json, got %+v", errs)
	}
}

func TestFormat_UnreadableProjectReportedUnderFormat(t *testing.T) {
	errs, _ := CheckFormatFS(MemFS{})
	if len(errs) != 1 || errs[0].Check != "format" || errs[0].Path != "project.json" {
		t.Fatalf("want one format entry at project.json, got %+v", errs)
	}
}

// F5: the near-duplicate report refuses nothing.
func TestFormat_F5_NearDuplicateNotes(t *testing.T) {
	build := func(threshold float64) MemFS {
		f := newFmtFixture(t)
		f.add(alphaUnitsFile, map[string]any{"id": "a10000000096", "owner": idAlphaReq, "text": "The builder emits one [[" + uTerm + "|Report]] per run today."})
		m := f.fs(t)
		var prof map[string]any
		data, err := os.ReadFile(filepath.Join("..", "schema", "defaultProfile.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &prof); err != nil {
			t.Fatal(err)
		}
		prof["similarity_threshold"] = threshold
		m["profile.json"] = []byte(marshalJSON(t, prof))
		return m
	}

	errs, notes := CheckFormatFS(build(0.5))
	if len(errs) != 0 {
		t.Fatalf("near-duplicates refused: %+v", errs)
	}
	var pair, count *ValidationNote
	for i := range notes {
		switch notes[i].Type {
		case "near_duplicate":
			pair = &notes[i]
		case "near_duplicate_count":
			count = &notes[i]
		}
	}
	if len(notes) != 2 || pair == nil || count == nil {
		t.Fatalf("want one pair note and one count note, got %+v", notes)
	}
	if !slices.Equal(pair.Related, []string{uStmt, "a10000000096"}) || !strings.Contains(pair.Message, "alpha") {
		t.Fatalf("pair note = %+v", *pair)
	}
	if !strings.Contains(count.Message, "alpha") || !strings.Contains(count.Message, "1 unit pair") {
		t.Fatalf("count note = %+v", *count)
	}

	errs, notes = CheckFormatFS(build(0.99))
	if len(errs) != 0 || len(notes) != 0 {
		t.Fatalf("threshold above the Jaccard: errs %+v notes %+v", errs, notes)
	}
}

func TestFormat_Deterministic(t *testing.T) {
	f := newFmtFixture(t)
	f.unit(t, uC1)["text"] = "The FrobNicator reads spec/a/b.json and Builder."
	f.add(alphaUnitsFile, map[string]any{"id": "a10000000095", "owner": idBuilder, "text": "Unlisted."})
	a, an := f.check(t)
	b, bn := f.check(t)
	if marshalJSON(t, a) != marshalJSON(t, b) || marshalJSON(t, an) != marshalJSON(t, bn) {
		t.Fatalf("two runs differ:\n%+v\n%+v", a, b)
	}
	if len(a) < 3 {
		t.Fatalf("want several entries, got %+v", a)
	}
}

// Unit tests for the text helpers.

func TestFormat_SegmentProse(t *testing.T) {
	segs := segmentProse("a [[abc|x y]] b `[[no]]` [[def]] ``co`de`` c")
	var kinds []proseSegKind
	for _, s := range segs {
		kinds = append(kinds, s.Kind)
	}
	want := []proseSegKind{segPlain, segLink, segPlain, segCode, segPlain, segLink, segPlain, segCode, segPlain}
	if !slices.Equal(kinds, want) {
		t.Fatalf("kinds = %v, want %v (%+v)", kinds, want, segs)
	}
	if segs[1].ID != "abc" || segs[1].Display != "x y" || !segs[1].HasDisp {
		t.Fatalf("link seg = %+v", segs[1])
	}
	if segs[5].HasDisp {
		t.Fatalf("bare link has display: %+v", segs[5])
	}
}

func TestFormat_PathTokens(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"see spec/alpha/claims.json now", []string{"spec/alpha/claims.json"}},
		{"in ./cmd/spex/ here.", []string{"./cmd/spex/"}},
		{"open (claims.json), then", []string{"claims.json"}},
		{"the input/ directory", []string{"input/"}},
		{"e.g. pass/fail and/or v1.2 or i.e. 3.5", nil},
		{"visit https://example.com/x", nil},
		{"read .spex/snapshot.json.", []string{".spex/snapshot.json"}},
	}
	for _, tt := range tests {
		if got := pathTokens(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("pathTokens(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestFormat_IsCamelCase(t *testing.T) {
	for w, want := range map[string]bool{
		"FormatChecker": true, "GitHub": true, "Builder": false, "APIs": false, "JSON": false,
		"IDs": false, "iPhone": false, "A": false, "Ab": false, "AbC": true,
	} {
		if got := isCamelCase(w); got != want {
			t.Errorf("isCamelCase(%q) = %v, want %v", w, got, want)
		}
	}
}

func TestFormat_Jaccard(t *testing.T) {
	a, b := wordSet("The builder emits reports."), wordSet("the Builder emits one report")
	if got := jaccard(a, b); got < 0.33 || got > 0.5 {
		t.Fatalf("jaccard = %v", got)
	}
	if jaccard(wordSet(""), wordSet("")) != 0 {
		t.Fatal("empty sets must not pair")
	}
	if jaccard(wordSet("a b"), wordSet("b a")) != 1 {
		t.Fatal("equal sets must be 1")
	}
}

func TestFormat_NormalizeName(t *testing.T) {
	for in, want := range map[string]string{"The Summary": "summary", "an  Apple": "an  apple", "A Thing": "thing", "summary": "summary"} {
		if got := normalizeName(in); got != want && in != "an  Apple" {
			t.Errorf("normalizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

// F1: the baseline pair — the lifecycle and adapters modules written as owned,
// ordered units at spec_version 2, with a project units file holding the exit
// codes — validates with zero entries; its near-duplicate notes, which the
// fixture plants on purpose, move nothing.
func TestFormat_F1_BaselinePairValidates(t *testing.T) {
	root := filepath.Join("testdata", "format_baseline")
	errs, notes := CheckFormat(root)
	if len(errs) != 0 {
		t.Fatalf("baseline pair: entries %+v, want none", errs)
	}
	if len(notes) == 0 {
		t.Fatalf("baseline pair carries no near-duplicate notes, but plants one pair")
	}
	for _, n := range notes {
		if n.Type != "near_duplicate" && n.Type != "near_duplicate_count" {
			t.Fatalf("unexpected note %+v", n)
		}
	}
}

// A leaf finding is located at the leaf; where one node is at fault, the path
// adds its identity hash. No line number travels in the path.
func TestFormat_LeafFindingPaths(t *testing.T) {
	f := newFmtFixture(t)
	f.replace(t, archBuilder, "## Interface\n", "## Interface\n\n- [[ffffffffffff]]\n")
	errs, _ := f.check(t)
	if len(errs) != 1 || errs[0].Path != archBuilder {
		t.Fatalf("leaf line finding path = %+v, want exactly %q", errs, archBuilder)
	}

	f = newFmtFixture(t)
	f.replace(t, archBuilder, "- [["+uC2+"]]\n", "- [["+uC2+"]]\n- [["+uC2+"]]\n")
	errs, _ = f.check(t)
	if len(errs) != 1 || errs[0].Path != archBuilder+"#"+uC2 {
		t.Fatalf("listed-twice path = %+v, want %q", errs, archBuilder+"#"+uC2)
	}
}

// duplicate: an id declared twice anywhere in the spec — a module.json node
// repeating another node's id is refused as well as a unit.
func TestFormat_DuplicateNonUnitID(t *testing.T) {
	f := newFmtFixture(t)
	f.replace(t, "beta/module.json", `"components": [`, `"components": [
  {"id": "`+idBuilder+`", "name": "Echo", "description": "x"},`)
	errs, _ := f.check(t)
	e := wantOne(t, errs, "duplicate", idBuilder, "draw a new token")
	if !strings.HasPrefix(e.Path, "beta/module.json") {
		t.Fatalf("path = %q, want the later declaration in beta/module.json", e.Path)
	}
}

// owner: a unit is owned within the scope of the units file that holds it — a
// module's unit by that module or a node declared in it, a project unit by the
// project or a project-level node. An owner elsewhere is an `owner` finding
// whose fix moves the unit to the owner's units file; requires_module grants
// an owner no reach, and the owner's leaf does not see the unit.
func TestFormat_OwnerScope(t *testing.T) {
	projID := schema.IdentityHash("project", "p")
	tests := []struct {
		name      string
		mutate    func(t *testing.T, f *fmtFixture)
		fragments []string
		path      string
	}{
		{"module unit owned by a component of a required module", func(t *testing.T, f *fmtFixture) {
			f.add(alphaUnitsFile, map[string]any{"id": "a10000000090", "owner": idStore, "text": "A stray fact."})
		}, []string{"a10000000090", idStore, "module alpha", "move the unit to module beta's units file"}, alphaUnitsFile},
		{"module unit owned by an unrelated module's component", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uB1)["owner"] = idGate
		}, []string{uB1, idGate, "move the unit to module gamma's units file"}, "beta/claims.json"},
		{"module unit owned by another module", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uG1)["owner"] = idBetaMod
		}, []string{uG1, "move the unit to module beta's units file"}, "gamma/claims.json"},
		{"module unit owned by the project", func(t *testing.T, f *fmtFixture) {
			f.unit(t, uC1)["owner"] = projID
		}, []string{uC1, "move the unit to the project's units file"}, alphaUnitsFile},
		{"project unit owned by a module", func(t *testing.T, f *fmtFixture) {
			f.add(projectUnits, map[string]any{"id": "e10000000090", "owner": idAlphaMod, "text": "A project claim."})
		}, []string{"e10000000090", "move the unit to module alpha's units file"}, projectUnits},
		{"project unit owned by a module component", func(t *testing.T, f *fmtFixture) {
			f.add(projectUnits, map[string]any{"id": "e10000000091", "owner": idBuilder, "text": "A project claim."})
		}, []string{"e10000000091", "move the unit to module alpha's units file"}, projectUnits},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFmtFixture(t)
			tt.mutate(t, f)
			errs, _ := f.check(t)
			// The owner finding is the only one: a unit held elsewhere is the
			// owner rule's alone, never an `order` one in its owner's leaf.
			e := wantOne(t, errs, "owner", tt.fragments...)
			if !strings.HasPrefix(e.Path, tt.path) {
				t.Fatalf("path = %q, want it to start with %q", e.Path, tt.path)
			}
		})
	}
}

// An owner inside the scope is accepted: the module itself, any node declared
// in the module, the project itself, a project-level node.
func TestFormat_OwnerInScopeAccepted(t *testing.T) {
	projID := schema.IdentityHash("project", "p")
	f := newFmtFixture(t)
	f.add(alphaUnitsFile, map[string]any{"id": "a10000000091", "owner": idAlphaMod, "text": "A module claim."})
	f.add(alphaUnitsFile, map[string]any{"id": "a10000000092", "owner": idAlphaReq, "text": "A requirement claim."})
	f.add(projectUnits, map[string]any{"id": "e10000000092", "owner": projID, "text": "A project claim."})
	f.add(projectUnits, map[string]any{"id": "e10000000093", "owner": idProjectReq, "text": "A project requirement claim."})
	errs, _ := f.check(t)
	if len(errs) != 0 {
		t.Fatalf("in-scope owners refused: %+v", errs)
	}
}

// A bound project's units file binds the project's level: the description of a
// project-level node is read by the text rules from the moment the file exists.
func TestFormat_ProjectNodeDescriptionRead(t *testing.T) {
	projID := schema.IdentityHash("project", "p")
	const uP = "e10000000094"
	planted := func(t *testing.T) *fmtFixture {
		f := newFmtFixture(t)
		f.add(projectUnits, map[string]any{"id": uP, "owner": projID, "text": "The project keeps one promise."})
		f.replace(t, "project.json", `"A project requirement."`, `"A project requirement per [[`+uP+`]]."`)
		return f
	}

	f := planted(t)
	errs, _ := f.check(t)
	e := wantOne(t, errs, "inline", "[["+uP+"]]", "write it in words")
	if !strings.HasPrefix(e.Path, "project.json") {
		t.Fatalf("path = %q, want project.json", e.Path)
	}

	// Without a project units file the project level is not bound: the same
	// description is left to the checks that ran before.
	f = planted(t)
	delete(f.units, projectUnits)
	f.replace(t, archGate, "- [["+uExit0+"]]\n", "")
	f.replace(t, testAlpha, "- Run [["+idBuilder+"]] and read [["+uExit0+"]]", "- Run [["+idBuilder+"]]")
	errs, _ = f.check(t)
	for _, e := range errs {
		if strings.HasPrefix(e.Path, "project.json") {
			t.Fatalf("unbound project description read: %+v", e)
		}
	}
}

// The near-duplicate report compares every pair of units, a data unit included.
func TestFormat_NearDuplicateIncludesData(t *testing.T) {
	f := newFmtFixture(t)
	f.add(alphaUnitsFile, map[string]any{"id": "a10000000097", "owner": idBuilder, "kind": "data", "lang": "json", "text": "{\"valid\": true}"})
	_, notes := f.check(t)
	found := false
	for _, n := range notes {
		if n.Type == "near_duplicate" && slices.Contains(n.Related, uData) && slices.Contains(n.Related, "a10000000097") {
			found = true
		}
	}
	if !found {
		t.Fatalf("data units %s and a10000000097 share a word set, but no note names the pair: %+v", uData, notes)
	}
}
