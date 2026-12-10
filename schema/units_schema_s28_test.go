package schema

import (
	"strings"
	"testing"
)

// s28ModuleUnits is the module `m` units file of S28: one unit of each kind —
// a statement owned by a component, a rationale owned by a module
// requirement, a data unit with lang, a term with label and retired, and an
// api-owned statement with slot usage. The two %s slots are the rationale's
// kind and the term's retired.
const s28ModuleUnits = `{"units":[
	{"id":"a00000000001","name":"statement 1","owner":"c00000000001","kind":"statement","text":"A statement."},
	{"id":"a00000000002","name":"rationale 1","owner":"d00000000001","kind":%s,"text":"A rationale."},
	{"id":"a00000000003","name":"data 1","owner":"c00000000001","kind":"data","lang":"json","text":"{}"},
	{"id":"a00000000004","name":"term 1","owner":"c00000000001","kind":"term","label":"Spec","retired":%s,"text":"A definition."},
	{"id":"a00000000005","name":"api 1","owner":"e00000000001","kind":"statement","slot":"usage","text":"Usage."}
]}`

// s28ProjectUnits is the project claims.json of S28: one exit_code unit with
// label and value, owned by the project identity.
const s28ProjectUnits = `{"units":[
	{"id":"b00000000001","name":"exit ok","owner":"f00000000001","kind":"exit_code","label":"ok","value":%s,"text":"Success."}
]}`

// TestFR3_S28_UnitsFileHeldByComposedSchema covers S28's schema half: the
// composed units schema accepts a file with one unit of each kind and,
// for each of three copies breaking one unit's shape, refuses it at the
// unit's index under units and the broken field; the restored copy passes.
// A data unit without lang passes the schema, which declares fields without
// pairing them to kinds (the format check's fields rule refuses it).
func TestFR3_S28_UnitsFileHeldByComposedSchema(t *testing.T) {
	data, err := UnitsSchema()
	if err != nil {
		t.Fatalf("UnitsSchema(): %v", err)
	}
	sch := compileSchema(t, data)

	module := func(kind, retired string) string {
		return strings.Replace(strings.Replace(s28ModuleUnits, "%s", kind, 1), "%s", retired, 1)
	}
	project := func(value string) string { return strings.Replace(s28ProjectUnits, "%s", value, 1) }

	const okKind, okRetired, okValue = `"rationale"`, `["Specification"]`, `0`

	if err := validateJSON(t, sch, []byte(module(okKind, okRetired))); err != nil {
		t.Fatalf("module units file with one unit of each kind is refused: %v", err)
	}
	if err := validateJSON(t, sch, []byte(project(okValue))); err != nil {
		t.Fatalf("project units file with an exit_code is refused: %v", err)
	}

	tests := []struct {
		name     string
		broken   string
		restored string
		at       string
	}{
		{"rationale kind remark", module(`"remark"`, okRetired), module(okKind, okRetired), "/units/1/kind"},
		{"term retired as string", module(okKind, `"Specification"`), module(okKind, okRetired), "/units/3/retired"},
		{"exit code value as string", project(`"0"`), project(okValue), "/units/0/value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJSON(t, sch, []byte(tt.broken))
			if err == nil {
				t.Fatalf("units schema accepted the broken copy")
			}
			if !strings.Contains(err.Error(), "'"+tt.at+"'") {
				t.Fatalf("want error at %s, got: %v", tt.at, err)
			}
			if err := validateJSON(t, sch, []byte(tt.restored)); err != nil {
				t.Fatalf("the restored copy is refused: %v", err)
			}
		})
	}

	t.Run("data unit without lang passes the schema", func(t *testing.T) {
		doc := `{"units":[{"id":"a00000000003","name":"data 1","owner":"c00000000001","kind":"data","text":"{}"}]}`
		if err := validateJSON(t, sch, []byte(doc)); err != nil {
			t.Fatalf("a data unit without lang is refused by the schema (the fields rule's job): %v", err)
		}
	})
}
