package schema

import (
	"encoding/json"
	"fmt"
)

// UnitsSchema returns the composed JSON Schema for a units file, composed
// from the built-in default profile — the zero-argument convenience over
// [ComposeUnitsSchema], like [ProjectSchema] and [ModuleSchema]. Under the
// default profile the units file is claims.json.
func UnitsSchema() ([]byte, error) {
	return ComposeUnitsSchema(DefaultProfile())
}

// ComposeUnitsSchema composes the JSON Schema of the units file from the
// field declarations of the type p's units file declaration names, through
// the same path project.json and module.json compose their entries: one
// property per declared field — typed, bounded, enum-constrained, a list of
// text composing as an array of non-empty strings, the any-type reference
// as an identity-hash scalar — on the universal envelope, with
// additionalProperties:false. The document is an object holding one
// "units" array of those entries.
//
// A profile declaring no units file declares no unit type, and composes no
// schema: the result is nil with no error. The schema declares fields and
// their shapes only; which unit kind requires which field is the format
// check's rule, not this document's.
func ComposeUnitsSchema(p *Profile) ([]byte, error) {
	if p.UnitsFile == nil {
		return nil, nil
	}
	unit, ok := unitNodeType(p)
	if !ok {
		return nil, fmt.Errorf("schema: compose units schema: units file declaration names undeclared type %q", p.UnitsFile.Type)
	}
	entry := genericNodeDef(ModuleNodeType{
		Name:            unit.Name,
		PluralKey:       "units",
		RequiresContent: unit.RequiresContent,
		Fields:          unit.Fields,
		Comment:         unit.Comment,
	}, nil)

	doc := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"$id":                  "https://spexmachina.dev/schema/" + p.UnitsFile.File,
		"title":                "Spex Machina Units File",
		"description":          fmt.Sprintf("Schema for a units file (%s): one object holding the %s entries a module or the project owns.", p.UnitsFile.File, unit.Name),
		"type":                 "object",
		"required":             []any{"units"},
		"additionalProperties": false,
		"properties": map[string]any{
			"units": map[string]any{
				"type":        "array",
				"description": fmt.Sprintf("%s entries, in file order.", unit.Name),
				"items":       map[string]any{"$ref": "#/$defs/" + unit.Name},
			},
		},
		"$defs": map[string]any{unit.Name: entry},
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("schema: compose units schema: marshal: %w", err)
	}
	return out, nil
}

// unitNodeType returns the declaration of the unit type p's units file
// names, preferring the module-scoped declaration — the type is declared at
// both scopes and the two carry the same fields.
func unitNodeType(p *Profile) (NodeType, bool) {
	var found NodeType
	ok := false
	for _, t := range p.NodeTypes {
		if t.Name != p.UnitsFile.Type {
			continue
		}
		if !ok || t.Scope == "module" {
			found, ok = t, true
		}
	}
	return found, ok
}
