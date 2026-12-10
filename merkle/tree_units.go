package merkle

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"

	"github.com/dmitriyb/spexmachina/schema"
)

// unitItemRE matches a list line holding only a link to a unit: the one place
// an ordered leaf names a unit it carries. A link inside a sentence does not
// match, so it never pulls a unit into a carrier's hash.
var unitItemRE = regexp.MustCompile(`^\s*[-*] \[\[([^\]|]+)(?:\|[^\]]*)?\]\]\s*$`)

// lineRE splits a leaf into lines for unit-item matching.
var lineRE = regexp.MustCompile(`\r?\n`)

// unitIndex holds every unit leaf of the spec, read before any carrier is
// hashed: the project's units, each module's units keyed by module identity
// hash, the leaf hash of every unit by id, and the hashes of the units each
// owner owns.
type unitIndex struct {
	project []*Node
	module  map[string][]*Node
	byID    map[string]string   // unit identity hash → unit leaf hash
	byOwner map[string][]string // owner identity hash → hashes of its units
}

// ownedBy returns the leaf hashes of the units whose owner is id.
func (u *unitIndex) ownedBy(id string) []string {
	return u.byOwner[id]
}

// listedIn returns the leaf hashes of the units a leaf's unit items name —
// the list lines holding only a link to a unit, its own and those it
// references from elsewhere. A link to anything that is not a unit is
// ignored.
func (u *unitIndex) listedIn(content []byte) []string {
	var out []string
	for _, line := range lineRE.Split(string(content), -1) {
		m := unitItemRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if h, ok := u.byID[m[1]]; ok {
			out = append(out, h)
		}
	}
	return out
}

// loadUnits reads the units file beside project.json and beside each
// module.json, and builds one leaf per unit from a deterministic serialization
// of its fields. A profile that declares no units file, or a directory with no
// units file, yields no units; a file that cannot be read or parsed is an
// error naming it.
func loadUnits(fsys fs.FS, profile *schema.Profile, modules []schema.Module, displayDir string) (*unitIndex, error) {
	idx := &unitIndex{
		module:  map[string][]*Node{},
		byID:    map[string]string{},
		byOwner: map[string][]string{},
	}
	if profile.UnitsFile == nil {
		return idx, nil
	}
	var err error
	idx.project, err = readUnitsFile(fsys, profile, idx, "project", "", "", displayDir)
	if err != nil {
		return nil, err
	}
	for _, mod := range modules {
		nodes, err := readUnitsFile(fsys, profile, idx, "module", mod.Path, mod.ID, displayDir)
		if err != nil {
			return nil, fmt.Errorf("module %s: %w", mod.Name, err)
		}
		idx.module[mod.ID] = nodes
	}
	return idx, nil
}

func readUnitsFile(fsys fs.FS, profile *schema.Profile, idx *unitIndex, scope, dir, moduleHash, displayDir string) ([]*Node, error) {
	name := path.Join(dir, profile.UnitsFileName())
	data, err := fs.ReadFile(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("merkle: read %s: %w", dispPath(displayDir, name), err)
	}
	var doc struct {
		Units []map[string]interface{} `json:"units"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("merkle: parse %s: %w", dispPath(displayDir, name), err)
	}

	allowlist := unitAllowlist(profile, scope)
	var nodes []*Node
	for _, entry := range doc.Units {
		id, _ := entry["id"].(string)
		node, err := hashFields(entry, allowlist, id, profile.UnitTypeName(), moduleHash, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dispPath(displayDir, name), err)
		}
		nodes = append(nodes, node)
		idx.byID[id] = node.Hash
		if owner, _ := entry["owner"].(string); owner != "" {
			idx.byOwner[owner] = append(idx.byOwner[owner], node.Hash)
		}
	}
	return nodes, nil
}

// unitAllowlist is the hashed-field list of the unit type at scope. The type
// is declared at both scopes with the same fields; a profile declaring it at
// one scope only serves both from that declaration.
func unitAllowlist(profile *schema.Profile, scope string) []string {
	typ := profile.UnitTypeName()
	if l, ok := profile.HashedFields[scope+":"+typ]; ok {
		return l
	}
	for _, other := range []string{"module", "project"} {
		if l, ok := profile.HashedFields[other+":"+typ]; ok {
			return l
		}
	}
	return nil
}
