package schema

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	unitsHashA = "0123456789ab"
	unitsHashB = "ba9876543210"
)

// unitsDoc builds a units file document holding the given raw unit objects.
func unitsDoc(units ...string) []byte {
	return []byte(`{"units":[` + strings.Join(units, ",") + `]}`)
}

// TestFR3_U1_UnitsSchemaComposedFromDefaultProfile covers the third composed
// document: UnitsSchema is the units file's schema, composed from the
// default profile's claim declaration through the same path as the project
// and module schemas, and ComposeUnitsSchema over the resolved default
// profile is that same document.
func TestFR3_U1_UnitsSchemaComposedFromDefaultProfile(t *testing.T) {
	got, err := UnitsSchema()
	if err != nil {
		t.Fatalf("UnitsSchema: %v", err)
	}
	if !json.Valid(got) {
		t.Fatalf("UnitsSchema is not valid JSON: %s", got)
	}
	resolved, err := ResolveProfile(t.TempDir())
	if err != nil {
		t.Fatalf("ResolveProfile: %v", err)
	}
	composed, err := ComposeUnitsSchema(resolved)
	if err != nil {
		t.Fatalf("ComposeUnitsSchema: %v", err)
	}
	if !bytes.Equal(got, composed) {
		t.Fatalf("UnitsSchema differs from ComposeUnitsSchema over the resolved default profile")
	}

	var doc map[string]any
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if doc["additionalProperties"] != false {
		t.Errorf("root additionalProperties = %v, want false", doc["additionalProperties"])
	}
	required, _ := doc["required"].([]any)
	if len(required) != 1 || required[0] != "units" {
		t.Errorf("root required = %v, want [units]", required)
	}
	defs, _ := doc["$defs"].(map[string]any)
	if _, ok := defs["claim"]; !ok || len(defs) != 1 {
		t.Errorf("$defs = %v, want exactly claim", defs)
	}
}

// TestFR3_U2_UnitsSchemaHoldsUnits compiles the composed units schema and
// checks it holds a units file the way the module schema holds module.json:
// the envelope, each declared field's shape, additionalProperties:false.
func TestFR3_U2_UnitsSchemaHoldsUnits(t *testing.T) {
	data, err := UnitsSchema()
	if err != nil {
		t.Fatalf("UnitsSchema: %v", err)
	}
	sch := compileSchema(t, data)

	valid := unitsDoc(
		`{"id":"`+unitsHashA+`","name":"0f1e2d3c4b5a","owner":"`+unitsHashB+`","text":"A statement."}`,
		`{"id":"`+unitsHashB+`","name":"1f1e2d3c4b5a","owner":"`+unitsHashA+`","kind":"term","text":"Defined.","label":"Unit","retired":["claim"]}`,
		`{"id":"2f1e2d3c4b5a","name":"2f1e2d3c4b5a","owner":"`+unitsHashA+`","kind":"data","text":"{}","lang":"json"}`,
		`{"id":"3f1e2d3c4b5a","name":"3f1e2d3c4b5a","owner":"`+unitsHashA+`","kind":"exit_code","text":"Not found.","label":"not found","value":3}`,
		`{"id":"4f1e2d3c4b5a","name":"4f1e2d3c4b5a","owner":"`+unitsHashA+`","text":"Fills a slot.","slot":"usage"}`,
	)
	if err := validateJSON(t, sch, valid); err != nil {
		t.Fatalf("a conforming units file is rejected: %v", err)
	}
	if err := validateJSON(t, sch, []byte(`{"units":[]}`)); err != nil {
		t.Fatalf("an empty units array is rejected: %v", err)
	}

	base := func(extra string) []byte {
		return unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","owner":"` + unitsHashB + `","text":"T."` + extra + `}`)
	}
	tests := []struct {
		name string
		doc  []byte
	}{
		{"missing units array", []byte(`{}`)},
		{"unknown root key", []byte(`{"units":[],"extra":1}`)},
		{"unknown unit field", base(`,"bogus":1`)},
		{"kind outside the enumeration", base(`,"kind":"axiom"`)},
		{"retired not a list", base(`,"retired":"claim"`)},
		{"retired entry empty", base(`,"retired":[""]`)},
		{"value not an integer", base(`,"value":"3"`)},
		{"owner not an identity hash", unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","owner":"not-a-hash","text":"T."}`)},
		{"owner an array", unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","owner":["` + unitsHashB + `"],"text":"T."}`)},
		{"id not an identity hash", unitsDoc(`{"id":"XYZ","name":"0f1e2d3c4b5a","owner":"` + unitsHashB + `","text":"T."}`)},
		{"missing owner", unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","text":"T."}`)},
		{"missing text", unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","owner":"` + unitsHashB + `"}`)},
		{"empty text", base(`,"text":""`)},
		{"missing name", unitsDoc(`{"id":"` + unitsHashA + `","owner":"` + unitsHashB + `","text":"T."}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateJSON(t, sch, tt.doc); err == nil {
				t.Fatalf("units file accepted, want a schema error: %s", tt.doc)
			}
		})
	}
}

// TestFR3_U3_UnitsSchemaDeterministic pins that the units read returns the
// same bytes on every call, concurrently included — nothing is cached and
// nothing is left behind.
func TestFR3_U3_UnitsSchemaDeterministic(t *testing.T) {
	first, err := UnitsSchema()
	if err != nil {
		t.Fatalf("UnitsSchema: %v", err)
	}
	var wg sync.WaitGroup
	results := make([][]byte, 16)
	errs := make([]error, 16)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = UnitsSchema()
		}()
	}
	wg.Wait()
	for i := range results {
		if errs[i] != nil {
			t.Fatalf("goroutine %d: %v", i, errs[i])
		}
		if !bytes.Equal(first, results[i]) {
			t.Fatalf("goroutine %d returned different bytes", i)
		}
	}
}

// TestFR3_U4_UnitsSchemaFollowsTheProfile pins that the units schema is
// generated from the declared type's fields rather than frozen: a profile
// whose unit type declares an extra field reaches the composed document, and
// a profile declaring no units file composes none.
func TestFR3_U4_UnitsSchemaFollowsTheProfile(t *testing.T) {
	p := DefaultProfile()
	for i := range p.NodeTypes {
		if p.NodeTypes[i].Name != "claim" {
			continue
		}
		p.NodeTypes[i].Fields = append(slices.Clone(p.NodeTypes[i].Fields), Field{Name: "weight", Kind: FieldKindInteger, Minimum: intPtr(0)})
	}
	data, err := ComposeUnitsSchema(p)
	if err != nil {
		t.Fatalf("ComposeUnitsSchema: %v", err)
	}
	sch := compileSchema(t, data)
	doc := func(extra string) []byte {
		return unitsDoc(`{"id":"` + unitsHashA + `","name":"0f1e2d3c4b5a","owner":"` + unitsHashB + `","text":"T."` + extra + `}`)
	}
	if err := validateJSON(t, sch, doc(`,"weight":2`)); err != nil {
		t.Fatalf("declared weight field rejected: %v", err)
	}
	if err := validateJSON(t, sch, doc(`,"weight":-1`)); err == nil {
		t.Fatalf("weight below its minimum accepted")
	}

	none := DefaultProfile()
	none.UnitsFile = nil
	got, err := ComposeUnitsSchema(none)
	if err != nil {
		t.Fatalf("ComposeUnitsSchema with no units file: %v", err)
	}
	if got != nil {
		t.Fatalf("a profile declaring no units file composed %s, want none", got)
	}
}

func intPtr(i int) *int { return &i }
