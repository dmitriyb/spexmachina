package author

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/dmitriyb/spexmachina/merkle"
	"github.com/dmitriyb/spexmachina/schema"
	"github.com/dmitriyb/spexmachina/validator"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// This file is NodeEditor's unit half of spec/author/arch_node_editor.md,
// "Adding and removing a unit": a unit is the one declared type whose name
// the caller does not choose, it lives in a units file rather than under a
// plural key of module.json, and — for an owner whose type the profile marks
// ordered — it is also one list line of the owner's leaf.

// unitItemLineRE matches a leaf line holding nothing but one link to a unit:
// the "unit item" the format check's order rule reads (the same shape as the
// validator's own unit-item line).
var unitItemLineRE = regexp.MustCompile(`^\s*[-*]\s+\[\[([^\]|]*)\]\]\s*$`)

// unitNodeType returns the profile's declaration of the unit type at the
// scope a units file carries it: project-scoped beside project.json,
// module-scoped beside a module.json.
func unitNodeType(profile *schema.Profile, projectScope bool) (schema.NodeType, bool) {
	scope := "module"
	if projectScope {
		scope = "project"
	}
	for _, nt := range profile.NodeTypes {
		if profile.IsUnitType(nt.Name) && nt.Scope == scope {
			return nt, true
		}
	}
	return schema.NodeType{}, false
}

// drawToken draws a unit's name: 12 lowercase hex characters from r, the
// one thing about a unit that is random rather than derived.
func drawToken(r io.Reader) (string, error) {
	buf := make([]byte, 6)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("draw unit token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// unitPlacement is where a unit owned by ownerID lands: the units file
// beside the owner's module.json, or beside project.json for the project
// itself or a project-level node. found is false for an owner that names no
// node in the tree — the placement is then the project level, and the
// format check's own owner rule refuses the unit.
type unitPlacement struct {
	projectScope bool
	moduleName   string
	moduleDir    string
	unitsFile    string
	owner        nodeLocation
	ownerFound   bool
}

func placeUnit(mem validator.MemFS, profile *schema.Profile, ownerID string) (unitPlacement, error) {
	var proj schema.Project
	if err := json.Unmarshal(mem["project.json"], &proj); err != nil {
		return unitPlacement{}, fmt.Errorf("parse project.json: %w", err)
	}
	fallback := unitPlacement{projectScope: true, unitsFile: profile.UnitsFileName()}
	if ownerID == "" {
		return fallback, nil
	}
	if ownerID == schema.IdentityHash("project", proj.Name) {
		fallback.ownerFound = true
		return fallback, nil
	}
	loc, err := locateNode(mem, profile, ownerID)
	if err != nil {
		return fallback, nil
	}
	p := unitPlacement{owner: loc, ownerFound: true}
	switch {
	case loc.isModule:
		for _, m := range proj.Modules {
			if m.ID == ownerID {
				p.moduleName, p.moduleDir = m.Name, m.Path
			}
		}
	case loc.projectScope:
		p.projectScope = true
	default:
		p.moduleName, p.moduleDir = loc.moduleName, loc.moduleDir
	}
	if p.moduleName == "" {
		p.projectScope = true
	}
	p.unitsFile = path.Join(p.moduleDir, profile.UnitsFileName())
	return p, nil
}

// addUnit is Add's path for the profile's unit type.
func addUnit(specDir string, before validator.MemFS, profile *schema.Profile, input NodeAddInput) (*WriteReport, []RefusalEntry, error) {
	if input.Name != "" {
		return nil, nil, fmt.Errorf("author: node add: a %s's name is a drawn token, not given: omit the name", input.TypeName)
	}
	if input.Module != "" {
		return nil, nil, fmt.Errorf("author: node add: a %s is placed by its owner, not by --module", input.TypeName)
	}

	place, err := placeUnit(before, profile, input.Fields["owner"])
	if err != nil {
		return nil, nil, fmt.Errorf("author: node add: %w", err)
	}
	nt, declared := unitNodeType(profile, place.projectScope)
	if !declared {
		return nil, []RefusalEntry{undeclaredNodeTypeRefusal(input.TypeName, profile)}, nil
	}

	if place.ownerFound {
		if _, present := before[place.unitsFile]; !present {
			return nil, []RefusalEntry{unitsFileMissingRefusal(place, input.TypeName)}, nil
		}
	}

	if input.After != "" && !(place.ownerFound && place.owner.nodeType.Ordered && place.owner.nodeType.RequiresContent) {
		return nil, []RefusalEntry{afterWithoutLeafRefusal(input.After, input.Fields["owner"])}, nil
	}

	scope := "project"
	if !place.projectScope {
		scope = place.moduleName
	}
	var id, token string
	for {
		token, err = drawToken(rand.Reader)
		if err != nil {
			return nil, nil, fmt.Errorf("author: node add: %w", err)
		}
		id = schema.IdentityHash(scope, nt.Name, token)
		if _, taken := findDeclaringFileMem(before, id); !taken {
			break
		}
	}

	entry := map[string]any{"id": id, "name": token}
	for name, raw := range input.Fields {
		f, isDeclared := findField(nt, name)
		if !isDeclared {
			entry[name] = raw
			continue
		}
		val, err := convertFieldValue(f, raw)
		if err != nil {
			return nil, nil, fmt.Errorf("author: node add: %w", err)
		}
		entry[name] = val
	}

	if refusals, err := unitEntryRefusals(profile, nt, place.unitsFile, entry); err != nil {
		return nil, nil, fmt.Errorf("author: node add: %w", err)
	} else if len(refusals) > 0 {
		return nil, refusals, nil
	}

	after := cloneSpecFS(before)
	doc := map[string]any{}
	if _, present := before[place.unitsFile]; present {
		doc, err = decodeDoc(after, place.unitsFile)
		if err != nil {
			return nil, nil, fmt.Errorf("author: node add: %w", err)
		}
	}
	units, _ := doc["units"].([]any)
	doc["units"] = append(units, entry)
	data, err := marshalIndentNoEscape(canonicalizeUnitsDoc(doc, profile))
	if err != nil {
		return nil, nil, fmt.Errorf("author: node add: marshal %s: %w", place.unitsFile, err)
	}
	after[place.unitsFile] = append(data, '\n')

	if place.ownerFound && place.owner.nodeType.Ordered && place.owner.nodeType.RequiresContent {
		leaf, err := ownerLeafPath(before, place.owner, input.Fields["owner"])
		if err != nil {
			return nil, nil, fmt.Errorf("author: node add: %w", err)
		}
		updated, refusal := insertUnitItem(after[leaf], leaf, id, input.After)
		if refusal != nil {
			return nil, []RefusalEntry{*refusal}, nil
		}
		after[leaf] = updated
	}

	refusals, obligations, err := Report(os.DirFS(specDir), after, profile)
	if err != nil {
		return nil, nil, fmt.Errorf("author: node add: %w", err)
	}
	if len(refusals) > 0 {
		return nil, refusals, nil
	}

	written := changedPaths(before, after)
	if err := writeChanges(specDir, after, written); err != nil {
		return nil, nil, fmt.Errorf("author: node add: %w", err)
	}
	return &WriteReport{Written: written, Obligations: obligations}, nil, nil
}

// ownerLeafPath is the path, under the spec directory, of the content leaf
// of the content-bearing node loc names.
func ownerLeafPath(mem validator.MemFS, loc nodeLocation, id string) (string, error) {
	doc, err := decodeDoc(mem, loc.ownerFile)
	if err != nil {
		return "", err
	}
	content, ok := findEntryField(doc, loc.nodeType.PluralKey, id, "content")
	if !ok || content == "" {
		return "", fmt.Errorf("%s %q declares no content leaf", loc.nodeType.Name, loc.name)
	}
	leaf := path.Join(loc.moduleDir, content)
	if _, present := mem[leaf]; !present {
		return "", fmt.Errorf("the leaf %s of %s %q does not exist: scaffold it with spex leaf scaffold", leaf, loc.nodeType.Name, loc.name)
	}
	return leaf, nil
}

// insertUnitItem returns leaf's bytes with one unit item for id added: after
// the unit item naming after when it is given, at the end of the leaf
// otherwise. No other line changes. The refusal is non-nil when after names
// no unit item of the leaf.
func insertUnitItem(data []byte, leafPath, id, after string) ([]byte, *RefusalEntry) {
	lines := strings.Split(string(data), "\n")
	item := "- [[" + id + "]]"
	at := -1
	if after != "" {
		for i, l := range lines {
			if m := unitItemLineRE.FindStringSubmatch(l); m != nil && m[1] == after {
				at = i
				break
			}
		}
		if at < 0 {
			return nil, &RefusalEntry{
				Check:   "node",
				Message: fmt.Sprintf("%s holds no unit item for %s to insert after", leafPath, after),
				Path:    leafPath,
				Fix:     "name a unit the leaf already lists, or omit --after to append the item at the end of the leaf",
			}
		}
	} else {
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.TrimSpace(lines[i]) != "" {
				at = i
				break
			}
		}
	}

	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:at+1]...)
	out = append(out, item)
	out = append(out, lines[at+1:]...)
	res := strings.Join(out, "\n")
	if at+1 >= len(lines) && !strings.HasSuffix(res, "\n") {
		res += "\n"
	}
	return []byte(res), nil
}

// removeUnitItem returns leaf's bytes without the unit item lines naming id.
func removeUnitItem(data []byte, id string) ([]byte, bool) {
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	removed := false
	for _, l := range lines {
		if m := unitItemLineRE.FindStringSubmatch(l); m != nil && m[1] == id {
			removed = true
			continue
		}
		out = append(out, l)
	}
	return []byte(strings.Join(out, "\n")), removed
}

// unitsFileMissingRefusal is addUnit's own guard for an owner whose units
// file does not exist, in a module or beside project.json: a module comes
// under the format check only whole, and the project's units file binds the
// description of every project-level node the moment it exists, so the first
// units file is written deliberately, not as a side effect of adding one unit
// (arch_node_editor.md, "Adding and removing a unit").
func unitsFileMissingRefusal(p unitPlacement, typeName string) RefusalEntry {
	if p.projectScope {
		return RefusalEntry{
			Check:   "node",
			Message: fmt.Sprintf("the project carries no units file (%s); it binds the description of every project-level node the moment it exists", p.unitsFile),
			Path:    p.unitsFile,
			Fix:     fmt.Sprintf("write the project's units file first — %s, binding the descriptions of the project-level nodes to units — then run spex node add --type %s", p.unitsFile, typeName),
		}
	}
	where := fmt.Sprintf("module %q", p.moduleName)
	return RefusalEntry{
		Check:   "node",
		Message: fmt.Sprintf("%s carries no units file (%s); the first units file binds every leaf of %s to the unit format at once", where, p.unitsFile, where),
		Path:    p.unitsFile,
		Fix:     fmt.Sprintf("migrate %s to the unit format first — write its %s and rewrite its ordered leaves to list their units — then run spex node add --type %s", where, p.unitsFile, typeName),
	}
}

// afterWithoutLeafRefusal is addUnit's own guard for --after given for an
// owner that has no ordered leaf to insert into.
func afterWithoutLeafRefusal(after, owner string) RefusalEntry {
	return RefusalEntry{
		Check:   "node",
		Message: fmt.Sprintf("--after %s names an item, but owner %q has no ordered leaf to hold one", after, owner),
		Path:    "node add",
		Fix:     "omit --after: only an owner whose type the profile marks ordered has a leaf listing its units",
	}
}

// findDeclaringFileMem reports whether id is already declared anywhere in
// mem, by a plain scan of every JSON file's "id" values.
func findDeclaringFileMem(mem validator.MemFS, id string) (string, bool) {
	needle := []byte(`"id": "` + id + `"`)
	for key, data := range mem {
		if strings.HasSuffix(key, ".json") && strings.Contains(string(data), string(needle)) {
			return key, true
		}
	}
	return "", false
}

// removeUnit is Remove's path for a unit: its entry leaves its units file and
// its item leaves its owner's leaf. A leaf that lists it elsewhere, or a text
// that links it, is left naming nothing, and the same sweep every removal
// gets finds it.
func removeUnit(specDir string, before validator.MemFS, profile *schema.Profile, loc nodeLocation, input NodeRemoveInput) (*WriteReport, []RefusalEntry, error) {
	doc, err := decodeDoc(before, loc.ownerFile)
	if err != nil {
		return nil, nil, fmt.Errorf("author: node remove: %w", err)
	}
	after := cloneSpecFS(before)
	afterDoc, err := decodeDoc(after, loc.ownerFile)
	if err != nil {
		return nil, nil, fmt.Errorf("author: node remove: %w", err)
	}
	removeEntry(afterDoc, "units", input.ID)
	data, err := marshalIndentNoEscape(canonicalizeUnitsDoc(afterDoc, profile))
	if err != nil {
		return nil, nil, fmt.Errorf("author: node remove: marshal %s: %w", loc.ownerFile, err)
	}
	after[loc.ownerFile] = append(data, '\n')

	ownerID, _ := findEntryField(doc, "units", input.ID, "owner")
	if ownerLoc, err := locateNode(before, profile, ownerID); err == nil && ownerLoc.nodeType.Ordered && ownerLoc.nodeType.RequiresContent {
		if leaf, err := ownerLeafPath(before, ownerLoc, ownerID); err == nil {
			if updated, removed := removeUnitItem(after[leaf], input.ID); removed {
				after[leaf] = updated
			}
		}
	}

	var obligations []merkle.DiffError
	if !input.Force {
		refusals, obls, err := Report(os.DirFS(specDir), after, profile)
		if err != nil {
			return nil, nil, fmt.Errorf("author: node remove: %w", err)
		}
		if len(refusals) > 0 {
			for i := range refusals {
				if strings.Contains(refusals[i].Message, input.ID) {
					refusals[i].Fix = fmt.Sprintf("remove the item or link naming unit %s at %s first, then remove the unit; or pass --force to remove it and list what it leaves dangling", input.ID, refusals[i].Path)
				}
			}
			return nil, refusals, nil
		}
		obligations = obls
	} else {
		obligations, err = forcedObligations(specDir, after, profile)
		if err != nil {
			return nil, nil, fmt.Errorf("author: node remove: %w", err)
		}
	}
	return finishRemove(specDir, before, after, "", loc, obligations)
}

// unitFieldOwnershipRefusal is Set's own guard for the two fields of a unit
// whose owning surface is not the one the generic table names: a unit's name
// is a drawn token, so no rename moves it, and its owner is set at creation
// only, so no edge command moves it either.
func unitFieldOwnershipRefusal(name string, loc nodeLocation, id string) (RefusalEntry, bool) {
	path := loc.ownerFile + ":/units/" + id
	switch name {
	case "name":
		return RefusalEntry{
			Check:   "node",
			Message: "a unit's name is a drawn token; spex node set does not change it",
			Path:    path,
			Fix:     "a unit's name is a drawn token and never changes; its text is edited with spex node set --field text=<text>, which keeps its id",
		}, true
	case "owner":
		return RefusalEntry{
			Check:   "node",
			Message: "a unit's owner is set at creation only",
			Path:    path,
			Fix:     "add the unit under the new owner with spex node add --type " + loc.nodeType.Name + " and remove this one with spex node remove",
		}, true
	}
	return RefusalEntry{}, false
}

// unitEntryRefusals checks one unit entry against the units-file schema the
// schema module composes from the profile's unit type — the declared fields,
// their kinds and enumerations, the required ones. The validator holds the
// format of a units file but not its field shapes, so an entry naming an
// undeclared kind or lacking its text would pass every validator check; the
// schema is the declaration a unit is held to (arch_node_editor.md, "Adding
// and removing a unit": "a kind that is not declared" is refused here), and
// each violation is reported as a schema entry carrying the declared kind or
// enumeration as its fix.
func unitEntryRefusals(profile *schema.Profile, nt schema.NodeType, file string, entry map[string]any) ([]RefusalEntry, error) {
	raw, err := schema.ComposeUnitsSchema(profile)
	if err != nil || raw == nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("parse units schema: %w", err)
	}
	if err := c.AddResource("units.schema.json", schemaDoc); err != nil {
		return nil, fmt.Errorf("add units schema: %w", err)
	}
	sch, err := c.Compile("units.schema.json")
	if err != nil {
		return nil, fmt.Errorf("compile units schema: %w", err)
	}
	data, err := json.Marshal(map[string]any{"units": []any{entry}})
	if err != nil {
		return nil, fmt.Errorf("marshal unit: %w", err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse unit: %w", err)
	}
	verr := sch.Validate(inst)
	if verr == nil {
		return nil, nil
	}
	ve, ok := verr.(*jsonschema.ValidationError)
	if !ok {
		return nil, verr
	}
	id, _ := entry["id"].(string)
	var out []RefusalEntry
	var walk func(u *jsonschema.OutputUnit)
	walk = func(u *jsonschema.OutputUnit) {
		if len(u.Errors) > 0 {
			for i := range u.Errors {
				walk(&u.Errors[i])
			}
			return
		}
		if u.Error == nil {
			return
		}
		field := u.InstanceLocation[strings.LastIndex(u.InstanceLocation, "/")+1:]
		msg, fix := u.Error.String(), ""
		switch k := u.Error.Kind.(type) {
		case *kind.Required:
			quoted := make([]string, len(k.Missing))
			parts := make([]string, len(k.Missing))
			for i, m := range k.Missing {
				quoted[i] = "'" + m + "'"
				parts[i] = m
				if label := fieldKindLabel(m, nt); label != "" {
					parts[i] = fmt.Sprintf("%s (%s)", m, label)
				}
			}
			msg = "missing required property " + strings.Join(quoted, ", ")
			fix = "set the required field(s): " + strings.Join(parts, ", ")
		case *kind.AdditionalProperties:
			fix = disallowedFieldFix(nt)
		default:
			if label := fieldKindLabel(field, nt); label != "" && field != "" && !strings.HasPrefix(field, "units") {
				fix = fmt.Sprintf("%s must be %s", field, label)
			} else {
				fix = msg
			}
		}
		out = append(out, RefusalEntry{Check: "schema", Message: msg, Path: file + ":/units/" + id, Fix: fix})
	}
	walk(ve.DetailedOutput())
	return out, nil
}
