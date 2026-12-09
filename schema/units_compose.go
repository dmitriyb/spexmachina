package schema

import (
	"encoding/json"
	"fmt"
)

// unitsRootKey is the one property of a units file: the array holding its
// units.
const unitsRootKey = "units"

// UnitsNodeType returns the node type the profile's units file declaration
// names, converted to the ModuleNodeType shape the composition consumes, or
// false when the profile declares no units file or the declared type is
// absent. A unit type declared at both scopes (the default profile's claim)
// composes from its first declaration in profile order: the one units file
// schema holds a claims.json beside a module.json and beside project.json
// alike, and the default profile declares the two scopes identically.
func (p *Profile) UnitsNodeType() (ModuleNodeType, bool) {
	if p.UnitsFile == nil {
		return ModuleNodeType{}, false
	}
	for _, t := range p.NodeTypes {
		if t.Name != p.UnitsFile.Type {
			continue
		}
		return ModuleNodeType{
			Name:            t.Name,
			PluralKey:       t.PluralKey,
			RequiresContent: t.RequiresContent,
			Fields:          t.Fields,
			Comment:         t.Comment,
		}, true
	}
	return ModuleNodeType{}, false
}

// ComposeUnitsSchema composes the JSON Schema for the units file — the
// claims.json beside a module.json or project.json — from the field
// declarations of the type the profile's units file declaration names, the
// same way ComposeModuleSchema composes module.json: the frame supplies the
// envelope, the identity-hash pattern, the root document shape and
// additionalProperties:false, and the declared type's entry definition
// carries the identity-hash id, the non-empty name, and one property per
// declared field (a list-of-text field as an array of non-empty strings,
// the any-type owner reference as an identity-hash scalar). The document is
// an object holding one required units array. It declares fields and their
// shapes only; which unit kind requires which field is the format check's
// rule, not the schema's.
//
// A profile declaring no units file composes none: the result is nil with
// no error. A composed document is compact key-sorted JSON, the same bytes
// on every call.
func ComposeUnitsSchema(p *Profile) ([]byte, error) {
	t, ok := p.UnitsNodeType()
	if !ok {
		return nil, nil
	}
	doc := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"$id":                  "https://spexmachina.dev/schema/units.json",
		"title":                "Spex Machina Units File",
		"description":          fmt.Sprintf("Schema for a units file (%s), composed from the profile's %s declaration: an object holding one units array.", p.UnitsFile.File, t.Name),
		"type":                 "object",
		"required":             []any{unitsRootKey},
		"additionalProperties": false,
		"properties": map[string]any{
			unitsRootKey: map[string]any{
				"type":        "array",
				"description": fmt.Sprintf("%s entries declared by the resolved profile.", t.Name),
				"items":       map[string]any{"$ref": "#/$defs/" + t.Name},
			},
		},
		"$defs": map[string]any{
			t.Name: genericNodeDef(t, edgesSourcedAt(p.Edges, t.Name)),
		},
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("schema: compose units schema: marshal: %w", err)
	}
	return out, nil
}
