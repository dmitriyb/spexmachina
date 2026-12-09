package schema

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// TestFR3_U1_UnitsSchemaComposedFromClaimDeclaration covers
// arch_schema_loader.md's third composed document: the units file's schema,
// composed from the field declarations of the type the units file
// declaration names, held to the same envelope the neighbours carry.
func TestFR3_U1_UnitsSchemaComposedFromClaimDeclaration(t *testing.T) {
	data, err := UnitsSchema()
	if err != nil {
		t.Fatalf("UnitsSchema(): %v", err)
	}
	sch := compileSchema(t, data)

	valid := `{"units":[
		{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"A statement."},
		{"id":"cccccccccccc","name":"123456789abc","owner":"bbbbbbbbbbbb","kind":"term","label":"Spec","retired":["Specification"],"text":"A definition."},
		{"id":"dddddddddddd","name":"23456789abcd","owner":"bbbbbbbbbbbb","kind":"exit_code","label":"ok","value":0,"text":"Success."}
	]}`
	if err := validateJSON(t, sch, []byte(valid)); err != nil {
		t.Fatalf("a well-formed units file is refused: %v", err)
	}

	bad := []struct{ name, doc string }{
		{"missing owner", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","text":"x"}]}`},
		{"owner not an identity hash", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"NOPE","text":"x"}]}`},
		{"owner as an array", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":["bbbbbbbbbbbb"],"text":"x"}]}`},
		{"missing text", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb"}]}`},
		{"empty text", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":""}]}`},
		{"kind outside the enumeration", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","kind":"joke","text":"x"}]}`},
		{"retired entry empty", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","kind":"term","retired":[""],"text":"x"}]}`},
		{"value not an integer", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","value":"zero","text":"x"}]}`},
		{"undeclared field", `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"x","extra":1}]}`},
		{"id not an identity hash", `{"units":[{"id":"short","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"x"}]}`},
		{"undeclared top-level key", `{"units":[],"claims":[]}`},
		{"no units array", `{}`},
	}
	for _, tt := range bad {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateJSON(t, sch, []byte(tt.doc)); err == nil {
				t.Fatalf("units schema accepted %s", tt.doc)
			}
		})
	}
}

// TestFR3_U2_UnitTypeSkippedInNeighbours: the unit type never becomes an
// array of project.json or module.json, so a claims array there is refused.
func TestFR3_U2_UnitTypeSkippedInNeighbours(t *testing.T) {
	for name, read := range map[string]func() ([]byte, error){"project": ProjectSchema, "module": ModuleSchema} {
		data, err := read()
		if err != nil {
			t.Fatalf("%s schema: %v", name, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		if _, ok := doc["properties"].(map[string]any)["claims"]; ok {
			t.Errorf("%s schema carries a claims array; the units file declaration's type must be skipped", name)
		}
	}
}

// TestFR3_U3_NoUnitsFileDeclaredComposesNone: a profile declaring no units
// file composes no units schema.
func TestFR3_U3_NoUnitsFileDeclaredComposesNone(t *testing.T) {
	p := DefaultProfile()
	p.UnitsFile = nil
	data, err := ComposeUnitsSchema(p)
	if err != nil {
		t.Fatalf("ComposeUnitsSchema: %v", err)
	}
	if data != nil {
		t.Fatalf("composed %s for a profile declaring no units file, want none", data)
	}
}

// TestFR3_U4_UnitsSchemaFollowsTheDeclaration: a profile's own field
// declarations on the unit type reach the composed document, and the
// declared file name keys its $id.
func TestFR3_U4_UnitsSchemaFollowsTheDeclaration(t *testing.T) {
	p := DefaultProfile()
	p.UnitsFile = &UnitsFile{Type: "claim", File: "units.json"}
	for i := range p.NodeTypes {
		if p.NodeTypes[i].Name == "claim" {
			p.NodeTypes[i].Fields = append(p.NodeTypes[i].Fields,
				Field{Name: "severity", Kind: FieldKindText, Enum: []string{"low", "high"}})
		}
	}
	data, err := ComposeUnitsSchema(p)
	if err != nil {
		t.Fatalf("ComposeUnitsSchema: %v", err)
	}
	if !strings.Contains(string(data), "schema/units.json") {
		t.Errorf("composed $id does not carry the declared file name: %s", data)
	}
	sch := compileSchema(t, data)
	ok := `{"units":[{"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"x","severity":"low"}]}`
	if err := validateJSON(t, sch, []byte(ok)); err != nil {
		t.Fatalf("declared field refused: %v", err)
	}
	if err := validateJSON(t, sch, []byte(strings.Replace(ok, `"low"`, `"medium"`, 1))); err == nil {
		t.Fatal("enumeration on the declared field not enforced")
	}
}

// TestFR3_U5_UnitsSchemaDeterministicAndConcurrent: the read is the same
// bytes on every call.
func TestFR3_U5_UnitsSchemaDeterministicAndConcurrent(t *testing.T) {
	first, err := UnitsSchema()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan []byte, 8)
	for i := 0; i < 8; i++ {
		go func() {
			b, _ := UnitsSchema()
			done <- b
		}()
	}
	for i := 0; i < 8; i++ {
		if b := <-done; !bytes.Equal(first, b) {
			t.Fatal("UnitsSchema differs between calls")
		}
	}
}
