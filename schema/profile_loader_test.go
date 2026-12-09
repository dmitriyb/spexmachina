package schema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stripVersion3Declarations removes from p every declaration profile format
// version 3 added — the unit type, ordered, step_sections, slots, the
// list-of-text fields, the units file and the similarity threshold — leaving
// the document an earlier-format author would have written. It does not
// touch profile_version or the version 2 conventions.
func stripVersion3Declarations(p *Profile) {
	var kept []NodeType
	for _, t := range p.NodeTypes {
		if t.Name == "claim" {
			continue
		}
		t.Ordered = false
		t.StepSections = nil
		t.Slots = nil
		var fields []Field
		for _, f := range t.Fields {
			if f.Kind == FieldKindTextList || f.AnyType {
				continue
			}
			fields = append(fields, f)
		}
		t.Fields = fields
		kept = append(kept, t)
	}
	p.NodeTypes = kept
	p.UnitsFile = nil
	p.SimilarityThreshold = nil
	delete(p.ImpactLevels, "claim")
	delete(p.Absorbable, "claim")
}

// defaultProfileCopy returns a deep copy of the default profile, safe to
// mutate.
func defaultProfileCopy(t *testing.T) *Profile {
	t.Helper()
	data, err := json.Marshal(DefaultProfile())
	if err != nil {
		t.Fatalf("marshal default profile: %v", err)
	}
	p, err := decodeProfile(data)
	if err != nil {
		t.Fatalf("decode default profile copy: %v", err)
	}
	return p
}

// resolveDoc writes p as spec/profile.json in a fresh spec dir and resolves
// it, returning the resolved profile or the resolution error and the file
// path the error is expected to name.
func resolveDoc(t *testing.T, p *Profile) (*Profile, string, error) {
	t.Helper()
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write profile.json: %v", err)
	}
	resolved, err := ResolveProfile(dir)
	return resolved, path, err
}

func marshalProfile(t *testing.T, p *Profile) string {
	t.Helper()
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	return string(data)
}

func typeAt(t *testing.T, p *Profile, scope, name string) NodeType {
	t.Helper()
	for _, nt := range p.NodeTypes {
		if nt.Scope == scope && nt.Name == name {
			return nt
		}
	}
	t.Fatalf("profile declares no %s-scoped type %q", scope, name)
	return NodeType{}
}

// TestFR9_P9_DefaultCarriesUnitDeclarations: the built-in default, resolved
// with no spec/profile.json, declares the claim type at both scopes, the
// ordered/step_sections/slots marks, the units file and the threshold.
func TestFR9_P9_DefaultCarriesUnitDeclarations(t *testing.T) {
	p, err := ResolveProfile(t.TempDir())
	if err != nil {
		t.Fatalf("ResolveProfile with no profile.json: %v", err)
	}
	if p.ProfileVersion == nil || *p.ProfileVersion != 3 {
		t.Fatalf("default profile_version = %v, want 3", p.ProfileVersion)
	}
	for _, scope := range []string{"project", "module"} {
		claim := typeAt(t, p, scope, "claim")
		if claim.RequiresContent {
			t.Errorf("%s claim carries a content leaf, want none", scope)
		}
		if p.ImpactLevels["claim"] != "structural" {
			t.Errorf("claim impact level = %q, want structural", p.ImpactLevels["claim"])
		}
		if d := p.Absorbable["claim"]; !d.Added || !d.Removed {
			t.Errorf("claim absorbable = %+v, want both directions", d)
		}
		if slices.Contains(p.PlanRelevant, "claim") {
			t.Errorf("claim is plan-relevant, want not")
		}
		var owner *Field
		for i, f := range claim.Fields {
			if f.Name == "owner" {
				owner = &claim.Fields[i]
			}
		}
		if owner == nil || !owner.AnyType || !owner.Cyclic || owner.Cardinality != "one" || !owner.Required {
			t.Errorf("%s claim owner = %+v, want a required cardinality-one cyclic any-type reference", scope, owner)
		}
	}
	for _, name := range []string{"component", "data_flow", "test_section"} {
		if !typeAt(t, p, "module", name).Ordered {
			t.Errorf("%s is not marked ordered", name)
		}
	}
	if typeAt(t, p, "module", "requirement").Ordered || typeAt(t, p, "module", "api").Ordered {
		t.Error("requirement/api must not be ordered")
	}
	if got := typeAt(t, p, "module", "test_section").StepSections; !slices.Equal(got, []string{"Scenarios", "Edge Cases"}) {
		t.Errorf("test_section step_sections = %v", got)
	}
	if got := typeAt(t, p, "module", "data_flow").StepSections; !slices.Equal(got, []string{"Steps"}) {
		t.Errorf("data_flow step_sections = %v", got)
	}
	if got := typeAt(t, p, "module", "data_flow").LeafSections; !slices.Equal(got, []string{"Data Shapes", "Steps"}) {
		t.Errorf("data_flow leaf_sections = %v", got)
	}
	if got := typeAt(t, p, "module", "api").Slots; !slices.Equal(got, []string{"usage", "options", "output", "exit_codes"}) {
		t.Errorf("api slots = %v", got)
	}
	if p.UnitTypeName() != "claim" || p.UnitsFileName() != "claims.json" || !p.IsUnitType("claim") || p.IsUnitType("component") {
		t.Errorf("units file = %+v, want type claim in claims.json", p.UnitsFile)
	}
	if p.Similarity() != 0.8 {
		t.Errorf("similarity threshold = %v, want the default 0.8", p.Similarity())
	}
}

// TestFR9_P9_EarlierVersionsResolveToTheDefault: the default written at
// profile_version 2 and at profile_version 1 (version 3 declarations, and
// for version 1 the conventions, omitted) resolves to the same document as
// the built-in default, and the printed document round-trips.
func TestFR9_P9_EarlierVersionsResolveToTheDefault(t *testing.T) {
	want := marshalProfile(t, DefaultProfile())

	t.Run("version 2", func(t *testing.T) {
		doc := defaultProfileCopy(t)
		stripVersion3Declarations(doc)
		two := 2
		doc.ProfileVersion = &two
		got, _, err := resolveDoc(t, doc)
		if err != nil {
			t.Fatalf("resolve version 2 document: %v", err)
		}
		if s := marshalProfile(t, got); s != want {
			t.Fatalf("version 2 document did not resolve to the default\ngot:  %s\nwant: %s", s, want)
		}
		again, _, err := resolveDoc(t, got)
		if err != nil {
			t.Fatalf("resolved document does not resolve again: %v", err)
		}
		if s := marshalProfile(t, again); s != want {
			t.Fatalf("resolved document does not round-trip\ngot:  %s\nwant: %s", s, want)
		}
	})

	t.Run("version 1", func(t *testing.T) {
		doc := defaultProfileCopy(t)
		stripVersion3Declarations(doc)
		doc.ProfileVersion = nil
		for i := range doc.NodeTypes {
			doc.NodeTypes[i].ContentPrefix = nil
			doc.NodeTypes[i].LeafSections = nil
		}
		got, _, err := resolveDoc(t, doc)
		if err != nil {
			t.Fatalf("resolve version 1 document: %v", err)
		}
		if s := marshalProfile(t, got); s != want {
			t.Fatalf("version 1 document did not resolve to the default\ngot:  %s\nwant: %s", s, want)
		}
	})
}

// TestFR9_P9_Version3DeclaresExactlyItsMarks: a version 3 document's unit
// declarations are taken as declared — nothing is filled in over them.
func TestFR9_P9_Version3DeclaresExactlyItsMarks(t *testing.T) {
	doc := defaultProfileCopy(t)
	for i := range doc.NodeTypes {
		nt := &doc.NodeTypes[i]
		nt.Ordered = false
		nt.StepSections = nil
		nt.Slots = nil
		switch nt.Name {
		case "component":
			nt.Ordered = true
		case "data_flow":
			nt.Ordered = true
			nt.StepSections = []string{"Steps"}
		case "api":
			nt.Slots = []string{"usage", "output"}
		}
	}
	doc.UnitsFile = &UnitsFile{Type: "claim", File: "units.json"}
	threshold := 0.6
	doc.SimilarityThreshold = &threshold

	got, _, err := resolveDoc(t, doc)
	if err != nil {
		t.Fatalf("resolve version 3 document: %v", err)
	}
	if got.UnitsFileName() != "units.json" || got.UnitTypeName() != "claim" || got.Similarity() != 0.6 {
		t.Errorf("units file %+v threshold %v, want units.json / claim / 0.6", got.UnitsFile, got.Similarity())
	}
	if !typeAt(t, got, "module", "component").Ordered || typeAt(t, got, "module", "test_section").Ordered {
		t.Error("ordered marks are not exactly the declared ones")
	}
	if typeAt(t, got, "module", "test_section").StepSections != nil {
		t.Error("test_section step_sections were filled in over a version 3 document")
	}
	if !slices.Equal(typeAt(t, got, "module", "api").Slots, []string{"usage", "output"}) {
		t.Errorf("api slots = %v, want [usage output]", typeAt(t, got, "module", "api").Slots)
	}
}

// TestFR9_P9_Version3OmittingUnitDeclarations: a version 3 document with no
// units file declares no unit type, and gets the default threshold.
func TestFR9_P9_Version3OmittingUnitDeclarations(t *testing.T) {
	doc := defaultProfileCopy(t)
	doc.UnitsFile = nil
	doc.SimilarityThreshold = nil
	got, _, err := resolveDoc(t, doc)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if got.UnitsFile != nil || got.UnitTypeName() != "" || got.UnitsFileName() != "" || got.IsUnitType("claim") {
		t.Errorf("units file = %+v, want none", got.UnitsFile)
	}
	if got.Similarity() != DefaultProfile().Similarity() {
		t.Errorf("similarity = %v, want the default profile's %v", got.Similarity(), DefaultProfile().Similarity())
	}
	// With no units file the claim type composes like any declared type.
	if !slices.ContainsFunc(got.ModuleNodeTypes(), func(n ModuleNodeType) bool { return n.Name == "claim" }) {
		t.Error("claim type should compose into module.json when no units file names it")
	}
}

// TestFR9_P10_Version3KeysAreMalformedOutOfPlace: every misplaced or
// premature unit declaration fails resolution with one message naming the
// file and the defective declaration.
func TestFR9_P10_Version3KeysAreMalformedOutOfPlace(t *testing.T) {
	two := 2
	tests := []struct {
		name string
		edit func(p *Profile)
		want []string
	}{
		{"ordered at version 2", func(p *Profile) {
			stripVersion3Declarations(p)
			p.ProfileVersion = &two
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "component" {
					p.NodeTypes[i].Ordered = true
				}
			}
		}, []string{"ordered", "profile_version 3"}},
		{"step_sections at version 2", func(p *Profile) {
			stripVersion3Declarations(p)
			p.ProfileVersion = &two
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "test_section" {
					p.NodeTypes[i].Ordered = true
					p.NodeTypes[i].StepSections = []string{"Scenarios"}
				}
			}
		}, []string{"step_sections", "profile_version 3"}},
		{"units_file at version 2", func(p *Profile) {
			stripVersion3Declarations(p)
			p.ProfileVersion = &two
			p.UnitsFile = &UnitsFile{Type: "component", File: "x.json"}
		}, []string{"units_file", "profile_version 3"}},
		{"similarity_threshold at version 2", func(p *Profile) {
			stripVersion3Declarations(p)
			p.ProfileVersion = &two
			v := 0.5
			p.SimilarityThreshold = &v
		}, []string{"similarity_threshold", "profile_version 3"}},
		{"text_list kind at version 2", func(p *Profile) {
			p.ProfileVersion = &two
			var kept []NodeType
			for _, t := range p.NodeTypes {
				if t.Name == "claim" {
					continue
				}
				kept = append(kept, t)
			}
			p.NodeTypes = kept
			p.UnitsFile = nil
			p.SimilarityThreshold = nil
			for i := range p.NodeTypes {
				p.NodeTypes[i].Ordered = false
				p.NodeTypes[i].StepSections = nil
				p.NodeTypes[i].Slots = nil
			}
		}, []string{"text_list", "profile_version 3"}},
		{"ordered on a type without a content leaf", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "api" {
					p.NodeTypes[i].Ordered = true
				}
			}
		}, []string{"ordered", `"api"`, "no content leaf"}},
		{"step section absent from leaf_sections", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "data_flow" {
					p.NodeTypes[i].StepSections = []string{"Nowhere"}
				}
			}
		}, []string{"step_sections", "Nowhere"}},
		{"step_sections on a type not ordered", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "component" {
					p.NodeTypes[i].Ordered = false
					p.NodeTypes[i].StepSections = []string{"Interface"}
				}
			}
		}, []string{"step_sections", "not marked ordered"}},
		{"slots on a content type", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "component" {
					p.NodeTypes[i].Slots = []string{"usage"}
				}
			}
		}, []string{"slots", `"component"`, "content leaf"}},
		{"duplicate slot", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "api" {
					p.NodeTypes[i].Slots = []string{"usage", "usage"}
				}
			}
		}, []string{"slots", "usage", "twice"}},
		{"threshold above 1", func(p *Profile) {
			v := 1.5
			p.SimilarityThreshold = &v
		}, []string{"similarity_threshold", "between 0 and 1"}},
		{"threshold below 0", func(p *Profile) {
			v := -0.1
			p.SimilarityThreshold = &v
		}, []string{"similarity_threshold", "between 0 and 1"}},
		{"units file names an undeclared type", func(p *Profile) {
			p.UnitsFile = &UnitsFile{Type: "ghost", File: "claims.json"}
		}, []string{"units_file", "ghost"}},
		{"units file with a path", func(p *Profile) {
			p.UnitsFile = &UnitsFile{Type: "claim", File: "sub/claims.json"}
		}, []string{"units_file", "bare file name"}},
		{"units file without a file", func(p *Profile) {
			p.UnitsFile = &UnitsFile{Type: "claim"}
		}, []string{"units_file", "file: required"}},
		{"any_type on a text field", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "api" {
					p.NodeTypes[i].Fields = append(p.NodeTypes[i].Fields, Field{Name: "loose", Kind: FieldKindText, AnyType: true})
				}
			}
		}, []string{"loose", "any_type", "reference"}},
		{"any_type beside targets", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "api" {
					p.NodeTypes[i].Fields = append(p.NodeTypes[i].Fields, Field{Name: "loose", Kind: FieldKindReference, AnyType: true, Targets: []string{"component"}})
				}
			}
		}, []string{"loose", "any_type excludes targets"}},
		{"module as an explicit target", func(p *Profile) {
			for i := range p.NodeTypes {
				if p.NodeTypes[i].Name == "api" {
					p.NodeTypes[i].Fields = append(p.NodeTypes[i].Fields, Field{Name: "loose", Kind: FieldKindReference, Targets: []string{"module"}})
				}
			}
		}, []string{"loose", "undeclared node type", "module"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := defaultProfileCopy(t)
			tt.edit(doc)
			_, path, err := resolveDoc(t, doc)
			if err == nil {
				t.Fatal("want a resolution error, got nil")
			}
			msg := err.Error()
			if !strings.Contains(msg, path) {
				t.Errorf("error does not name the file %s: %v", path, err)
			}
			for _, w := range tt.want {
				if !strings.Contains(msg, w) {
					t.Errorf("error does not contain %q: %v", w, err)
				}
			}
		})
	}
}

// TestFR9_P8_Version4NamesTheRange: a profile_version above the supported
// range fails with the file, the version and the range 1 to 3.
func TestFR9_P8_Version4NamesTheRange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	if err := os.WriteFile(path, []byte(`{"profile_version": 4}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ResolveProfile(dir)
	if err == nil {
		t.Fatal("want an error for profile_version 4")
	}
	for _, w := range []string{path, "4", "supported: 1-3"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error does not contain %q: %v", w, err)
		}
	}
}

// TestFR9_P8_UnknownUnitKeyIsMalformed: decoding stays strict for the new
// keys' neighbours — an undeclared key on a type or at the top level fails.
func TestFR9_P8_UnknownUnitKeyIsMalformed(t *testing.T) {
	for name, doc := range map[string]string{
		"top level": `{"profile_version": 3, "units": {"type": "claim"}}`,
		"on a type": `{"profile_version": 3, "node_types": [{"name": "x", "plural_key": "xs", "scope": "module", "order": true}]}`,
		"on a field": `{"profile_version": 3, "node_types": [{"name": "x", "plural_key": "xs", "scope": "module",
			"fields": [{"name": "f", "kind": "reference", "anytype": true}]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "profile.json"), []byte(doc), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := ResolveProfile(dir); err == nil || !strings.Contains(err.Error(), "profile.json") {
				t.Fatalf("want a malformed-document error naming profile.json, got %v", err)
			}
		})
	}
}

// TestFR9_UnitTypeIsSkippedByComposition: the type the units file declaration
// names never becomes an array of project.json or module.json — neither in
// the node-type views the composers consume nor in the composed documents.
func TestFR9_UnitTypeIsSkippedByComposition(t *testing.T) {
	p := DefaultProfile()
	for _, n := range p.ProjectNodeTypes() {
		if n.Name == "claim" {
			t.Errorf("ProjectNodeTypes carries the unit type")
		}
	}
	for _, n := range p.ModuleNodeTypes() {
		if n.Name == "claim" {
			t.Errorf("ModuleNodeTypes carries the unit type")
		}
	}
	for name, compose := range map[string]func() ([]byte, error){"project": ProjectSchema, "module": ModuleSchema} {
		data, err := compose()
		if err != nil {
			t.Fatalf("%s schema: %v", name, err)
		}
		if strings.Contains(string(data), `"claims"`) {
			t.Errorf("composed %s schema carries a claims array", name)
		}
	}
}

// TestFR9_AnyTypeReferenceExpandsInTheEdgeView: the any-type owner field's
// derived edge reaches every declared type, the project and the module, and
// is exempt from the cycle check for the unit type.
func TestFR9_AnyTypeReferenceExpandsInTheEdgeView(t *testing.T) {
	p := DefaultProfile()
	var owner *Edge
	for i, e := range p.Edges {
		if e.Kind == "owner" {
			owner = &p.Edges[i]
		}
	}
	if owner == nil {
		t.Fatal("no owner edge derived")
	}
	if !slices.Equal(owner.From, []string{"claim"}) {
		t.Errorf("owner edge From = %v, want [claim]", owner.From)
	}
	for _, want := range []string{"requirement", "component", "data_flow", "test_section", "api", "claim", "project", "module"} {
		if !slices.Contains(owner.To, want) {
			t.Errorf("owner edge To = %v, missing %q", owner.To, want)
		}
	}
	if !owner.CyclicForType("claim") {
		t.Error("owner on claim should be exempt from the cycle check")
	}
}

// TestFR9_P9_CustomUnitNamedTypeGetsNoUnitsFile: a version 2 document that
// declares its own type under the default's unit name keeps it as an ordinary
// declared type. Resolution adds no second unit type and fills in no units
// file — the composition skips the type a units file names, which would
// otherwise strip the project's own array from the composed schemas and fail
// its existing module.json on upgrade.
func TestFR9_P9_CustomUnitNamedTypeGetsNoUnitsFile(t *testing.T) {
	doc := defaultProfileCopy(t)
	stripVersion3Declarations(doc)
	doc.NodeTypes = append(doc.NodeTypes, NodeType{
		Name:      "claim",
		PluralKey: "claims",
		Scope:     "module",
		Fields: []Field{
			{Name: "statement", Kind: FieldKindText, Required: true},
		},
	})
	two := 2
	doc.ProfileVersion = &two

	got, _, err := resolveDoc(t, doc)
	if err != nil {
		t.Fatalf("resolve version 2 document with its own claim type: %v", err)
	}
	if got.UnitsFile != nil || got.UnitTypeName() != "" || got.IsUnitType("claim") {
		t.Errorf("units file = %+v, want none for a document declaring its own claim type", got.UnitsFile)
	}
	var claims []NodeType
	for _, nt := range got.NodeTypes {
		if nt.Name == "claim" {
			claims = append(claims, nt)
		}
	}
	if len(claims) != 1 || claims[0].Scope != "module" || !slices.ContainsFunc(claims[0].Fields, func(f Field) bool { return f.Name == "statement" }) {
		t.Errorf("claim types = %+v, want exactly the document's own module-scoped one", claims)
	}
	if _, ok := got.ImpactLevels["claim"]; ok {
		t.Errorf("impact level for the document's own claim type was filled in: %v", got.ImpactLevels)
	}
	if _, ok := got.Absorbable["claim"]; ok {
		t.Errorf("absorbable directions for the document's own claim type were filled in: %v", got.Absorbable)
	}
	if !slices.ContainsFunc(got.ModuleNodeTypes(), func(n ModuleNodeType) bool { return n.Name == "claim" }) {
		t.Error("the document's own claim type must compose into module.json")
	}
	if got.Similarity() != DefaultProfile().Similarity() {
		t.Errorf("similarity = %v, want the default's %v", got.Similarity(), DefaultProfile().Similarity())
	}
}
