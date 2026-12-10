package merkle

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/dmitriyb/spexmachina/schema"
)

// Node represents a node in the merkle tree. Leaf nodes correspond to spec
// content files, interior nodes correspond to modules or the project root.
// Nodes are keyed by identity hash — the same 12-character hex string stored
// in the JSON `id` field. Synthetic keys use "meta/" prefix for envelope leaves.
//
// The shape is the Hasher → TreeBuilder → SnapshotStore contract of
// spec/merkle/flow_hash_computation.md: a change to any field is a change to
// all three components. Children of an interior node are sorted by Key
// ascending (part of the hash contract). A unit is a leaf keyed by its
// identity hash, under its module's interior node or, for a project unit,
// under the root.
//
// A carrier of units — a requirement, an api, a module's meta leaf, an
// ordered content leaf — is hashed with Hasher's HashComposedLeaf over its own
// bytes and the hashes of the units it carries.
type Node struct {
	Key  string `json:"key"`
	Hash string `json:"hash"`
	Type string `json:"type"` // "leaf", "module", "project"
	// NodeType is a type name the resolved profile declares, or "meta" for
	// envelope leaves; empty on the root and on module interior nodes. The
	// vocabulary is open per profile — the default profile declares
	// "component", "requirement", "data_flow", "test_section", "api" and
	// "claim" — and a name loaded from a snapshot is carried as written.
	NodeType   string  `json:"node_type,omitempty"`
	Module     string  `json:"module,omitempty"` // identity hash of parent module ("" for project-level nodes)
	Children   []*Node `json:"children,omitempty"`
	moduleName string  // unexported; module name for ModuleNames extraction
}

// ModuleNames extracts a map of module identity hash → module name from the tree.
// Module names are stored during tree construction for downstream use.
func ModuleNames(tree *Node) map[string]string {
	names := map[string]string{}
	if tree == nil {
		return names
	}
	for _, child := range tree.Children {
		if child.Type == "module" {
			names[child.Module] = child.moduleName
		}
	}
	return names
}

// BuildTree constructs a merkle tree from the spec directory. It resolves
// the spec profile to learn which node types exist and how each JSON-backed
// type's leaf hashes, reads project.json to discover modules, then
// module.json files to discover content files, and hashes everything
// bottom-up. Nodes are keyed by identity hash.
func BuildTree(specDir string) (*Node, error) {
	return buildTree(os.DirFS(specDir), specDir)
}

// BuildTreeFS is BuildTree's in-memory-tree counterpart: it builds the same
// merkle tree by reading fsys rather than a directory on disk, so a tree a
// caller holds only in memory (never written) can be hashed exactly as a
// tree on disk would be.
func BuildTreeFS(fsys fs.FS) (*Node, error) {
	return buildTree(fsys, "")
}

// buildTree is BuildTree and BuildTreeFS's shared implementation. displayDir
// is the disk directory BuildTree names its leaf/read errors after —
// filepath.Join(displayDir, name) rather than the bare fsys-relative name —
// so a missing or unreadable file is reported by the path the caller passed
// in, not one relative to an fs.FS root the caller never sees. Empty from
// BuildTreeFS, since an in-memory tree has no disk path to name.
func buildTree(fsys fs.FS, displayDir string) (*Node, error) {
	profile, err := schema.ResolveProfileFS(fsys)
	if err != nil {
		return nil, fmt.Errorf("merkle: build tree: %w", err)
	}

	projLeaf, err := hashLeaf(fsys, "project.json", "meta/project", "meta", "", displayDir, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("merkle: build tree: %w", err)
	}

	rawProj, err := readRawFields(fsys, "project.json", displayDir)
	if err != nil {
		return nil, fmt.Errorf("merkle: build tree: %w", err)
	}

	modules, err := extractModules(rawProj)
	if err != nil {
		return nil, fmt.Errorf("merkle: build tree: %w", err)
	}

	// Units first: every carrier's hash composes the hashes of its units, and
	// an ordered leaf may list a unit of another module, so every units file
	// is read before any carrier is hashed.
	units, err := loadUnits(fsys, profile, modules, displayDir)
	if err != nil {
		return nil, fmt.Errorf("merkle: build tree: %w", err)
	}

	projNodes := append([]*Node(nil), units.project...)
	for _, nt := range profile.NodeTypes {
		if nt.Scope != "project" || profile.IsUnitType(nt.Name) {
			continue
		}
		nodes, err := buildTypeNodes(fsys, rawProj, nt, "", "", profile, displayDir, units)
		if err != nil {
			return nil, fmt.Errorf("merkle: build tree: %w", err)
		}
		projNodes = append(projNodes, nodes...)
	}

	var moduleNodes []*Node
	for _, mod := range modules {
		mNode, err := buildModule(fsys, mod, profile, displayDir, units)
		if err != nil {
			return nil, fmt.Errorf("merkle: build tree: %w", err)
		}
		moduleNodes = append(moduleNodes, mNode)
	}

	children := []*Node{projLeaf}
	children = append(children, projNodes...)
	children = append(children, moduleNodes...)

	sort.Slice(children, func(i, j int) bool {
		return children[i].Key < children[j].Key
	})

	childHashes := collectHashes(children)

	return &Node{
		Key:      "project",
		Hash:     HashChildren(childHashes),
		Type:     "project",
		Children: children,
	}, nil
}

func buildModule(fsys fs.FS, mod schema.Module, profile *schema.Profile, displayDir string, units *unitIndex) (*Node, error) {
	modDir := mod.Path
	modJSONPath := path.Join(modDir, "module.json")

	moduleHash := mod.ID

	metaKey := "meta/" + moduleHash
	// The meta leaf composes only the units the module itself owns, never the
	// units file whole.
	modLeaf, err := hashLeaf(fsys, modJSONPath, metaKey, "meta", moduleHash, displayDir, units.ownedBy(moduleHash), nil)
	if err != nil {
		return nil, fmt.Errorf("merkle: build module %s: %w", mod.Name, err)
	}

	rawMod, err := readRawFields(fsys, modJSONPath, displayDir)
	if err != nil {
		return nil, fmt.Errorf("merkle: build module %s: %w", mod.Name, err)
	}

	children := []*Node{modLeaf}
	children = append(children, units.module[moduleHash]...)

	for _, nt := range profile.NodeTypes {
		if nt.Scope != "module" || profile.IsUnitType(nt.Name) {
			continue
		}
		nodes, err := buildTypeNodes(fsys, rawMod, nt, modDir, moduleHash, profile, displayDir, units)
		if err != nil {
			return nil, fmt.Errorf("merkle: build module %s: %w", mod.Name, err)
		}
		children = append(children, nodes...)
	}

	// Sort leaf children by key for deterministic hashing.
	sort.Slice(children, func(i, j int) bool {
		return children[i].Key < children[j].Key
	})

	childHashes := collectHashes(children)

	return &Node{
		Key:        moduleHash,
		Hash:       HashChildren(childHashes),
		Type:       "module",
		Module:     moduleHash,
		Children:   children,
		moduleName: mod.Name,
	}, nil
}

// buildTypeNodes builds one leaf node per entry of a single profile-declared
// node type, found under its plural key in raw (project.json's or a
// module.json's top-level fields). A content-bearing type hashes each
// entry's referenced file, resolved against baseDir; a non-content type
// hashes a deterministic JSON serialization of the fields the resolved
// profile's allowlist names for "<scope>:<name>", composed with the hashes of
// the units it owns. An ordered content-bearing type composes the units its
// leaf lists as unit items; any other content-bearing type hashes from file
// bytes alone. An entry whose content
// field is the empty string is skipped silently — see "Empty content is not
// a node" in arch_tree_builder.md. A type absent from raw (no module in this
// spec declares it) contributes no nodes.
func buildTypeNodes(fsys fs.FS, raw map[string]json.RawMessage, nt schema.NodeType, baseDir, moduleHash string, profile *schema.Profile, displayDir string, units *unitIndex) ([]*Node, error) {
	data, ok := raw[nt.PluralKey]
	if !ok {
		return nil, nil
	}
	var entries []map[string]interface{}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("merkle: parse %s: %w", nt.PluralKey, err)
	}

	var nodes []*Node
	for _, entry := range entries {
		id, _ := entry["id"].(string)

		if nt.RequiresContent {
			content, _ := entry["content"].(string)
			if content == "" {
				continue
			}
			var listed func([]byte) []string
			if nt.Ordered {
				listed = units.listedIn
			}
			node, err := hashLeaf(fsys, path.Join(baseDir, content), id, nt.Name, moduleHash, displayDir, nil, listed)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)
			continue
		}

		allowlist := profile.HashedFields[nt.Scope+":"+nt.Name]
		node, err := hashFields(entry, allowlist, id, nt.Name, moduleHash, units.ownedBy(id))
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
	return nodes, nil
}

// hashFields creates a leaf node for a JSON-backed spec node — a
// requirement, an api, or any other non-content-bearing type the resolved
// profile declares — by hashing a deterministic serialization of the fields
// named in allowlist. A field absent from entry is excluded, and a string,
// array or object field present with its zero value is excluded too —
// matching the omitempty behavior of a plain Go value field. A numeric
// field is excluded only when absent: the source structs that predate this
// profile-driven rewrite hold optional numbers (e.g. a requirement's
// priority) behind a pointer specifically so an explicit 0 survives
// omitempty, so a decoded float64(0) is only "unset" when the key was never
// there — see isZeroJSONValue. Marshaling a map[string]interface{} sorts
// keys, so the serialization is sorted by construction.
func hashFields(entry map[string]interface{}, allowlist []string, key, nodeType, module string, unitHashes []string) (*Node, error) {
	fields := map[string]interface{}{}
	for _, name := range allowlist {
		v, ok := entry[name]
		if !ok || isZeroJSONValue(v) {
			continue
		}
		fields[name] = v
	}

	data, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("merkle: hash %s %s: %w", nodeType, key, err)
	}
	return &Node{
		Key:      key,
		Hash:     HashComposedLeaf(data, unitHashes),
		Type:     "leaf",
		NodeType: nodeType,
		Module:   module,
	}, nil
}

// isZeroJSONValue reports whether v — a value decoded from JSON into
// interface{} — is the zero value for its JSON type: absent (nil), an empty
// string, or an empty array/object. A JSON number is never reported zero
// here: hashFields already excludes a field absent from entry via its own
// map-key check, and treating a *present* 0 as zero too would make
// "priority": 0 hash identically to no priority at all — indistinguishable
// from the pre-profile behavior, which serialized any explicitly-set
// priority (0 included) and omitted only a truly absent one.
func isZeroJSONValue(v interface{}) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case []interface{}:
		return len(x) == 0
	case map[string]interface{}:
		return len(x) == 0
	default:
		return false
	}
}

// readRawFields reads a JSON file into its top-level fields, left
// unparsed as json.RawMessage, so a profile-declared array can be decoded
// generically by its plural key without a fixed Go struct field for every
// possible node type.
func readRawFields(fsys fs.FS, name, displayDir string) (map[string]json.RawMessage, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("merkle: read %s: %w", dispPath(displayDir, name), err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("merkle: parse %s: %w", dispPath(displayDir, name), err)
	}
	return raw, nil
}

// dispPath is what buildTree's leaf/read errors name a file by: name itself
// when displayDir is empty (BuildTreeFS, an in-memory tree with no disk path
// to name), or name joined onto displayDir (BuildTree's disk directory)
// otherwise — so an error names the path the caller passed to BuildTree,
// never one relative to the fs.FS root BuildTreeFS wraps it in.
func dispPath(displayDir, name string) string {
	if displayDir == "" {
		return name
	}
	return filepath.Join(displayDir, name)
}

// extractModules decodes project.json's "modules" array. Modules are the
// fixed interior-node concept — not a profile-declarable node type — so
// they are always read the same way regardless of the resolved profile.
func extractModules(raw map[string]json.RawMessage) ([]schema.Module, error) {
	data, ok := raw["modules"]
	if !ok {
		return nil, nil
	}
	var modules []schema.Module
	if err := json.Unmarshal(data, &modules); err != nil {
		return nil, fmt.Errorf("merkle: parse modules: %w", err)
	}
	return modules, nil
}

// hashLeaf creates a file-backed leaf: one composed hash over the file's bytes
// and the hashes of the units it carries — owned, passed in as unitHashes, and
// listed, read off the bytes by listed when non-nil. With no units the hash is
// the plain file hash.
func hashLeaf(fsys fs.FS, name, key, nodeType string, module string, displayDir string, unitHashes []string, listed func([]byte) []string) (*Node, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("merkle: hash leaf %s (%s): merkle: hash %s: %w", key, dispPath(displayDir, name), name, err)
	}
	if listed != nil {
		unitHashes = append(append([]string(nil), unitHashes...), listed(data)...)
	}
	return &Node{
		Key:      key,
		Hash:     HashComposedLeaf(data, unitHashes),
		Type:     "leaf",
		NodeType: nodeType,
		Module:   module,
	}, nil
}

func collectHashes(nodes []*Node) []string {
	hashes := make([]string, len(nodes))
	for i, n := range nodes {
		hashes[i] = n.Hash
	}
	return hashes
}

func readProject(fsys fs.FS) (*schema.Project, error) {
	data, err := fs.ReadFile(fsys, "project.json")
	if err != nil {
		return nil, fmt.Errorf("merkle: read project.json: %w", err)
	}
	var proj schema.Project
	if err := json.Unmarshal(data, &proj); err != nil {
		return nil, fmt.Errorf("merkle: parse project.json: %w", err)
	}
	return &proj, nil
}

func readModuleSpec(fsys fs.FS, name string) (*schema.ModuleSpec, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("merkle: read %s: %w", name, err)
	}
	var spec schema.ModuleSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("merkle: parse %s: %w", name, err)
	}
	return &spec, nil
}
