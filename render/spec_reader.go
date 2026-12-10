package render

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/dmitriyb/spexmachina/schema"
)

// SpecGraph holds the parsed spec directory as an in-memory graph — the one
// value SpecReader builds and hands to exactly one renderer (see
// flow_render_pipeline.md "Data Shapes"). Project and Modules[].Spec are
// the fixed envelope for today's five built-in node types; Profile,
// ProjectNodes and Modules[].Nodes are the same declarations read
// generically off the resolved profile's declared arrays, so a
// profile-declared type beyond the built-in five — invisible to the fixed
// fields — still reaches a renderer that walks Nodes instead. Content holds
// the text of every content leaf a project-scoped node names, keyed the same
// way as ModuleGraph.Content — a project-scoped type can be content-bearing
// too (ComposeProjectSchema gives one a required content path when
// RequiresContent is set), and this is the one place the pipeline reads it.
//
// Units holds every unit of the project's units file, in file order, each
// attached to its owner via Unit.Owner; UnitsByID is the one by-id index the
// graph carries, because a leaf item names a unit by its id alone. There is
// no by-id index over the declarations — a renderer resolving an edge target
// scans the declarations it already holds. Nothing is read from disk after
// the graph is built, so a renderer inlines only what the reader put here.
//
// ReadSpec fills both from the units files the resolved profile names; a spec
// with no units file leaves them empty and reads exactly as before.
type SpecGraph struct {
	Project      schema.Project
	Modules      []ModuleGraph
	Profile      *schema.Profile
	ProjectNodes []Node
	Content      map[string]string // relative path → markdown content, project-scoped nodes
	Units        []Unit            // project units, in units-file order
	UnitsByID    map[string]*Unit  // every unit of the graph, project and module, by id
}

// ModuleGraph holds a parsed module and its content leaves. Spec is the
// fixed envelope for the built-in five node types; Nodes carries the same
// module's entries read generically off the resolved profile's declared
// arrays — see SpecGraph. Units are the module's own units-file entries, in
// file order, each owned by a declaration of this module or by the module
// itself; SpecGraph.UnitsByID indexes them alongside the project's.
type ModuleGraph struct {
	Module  schema.Module
	Spec    schema.ModuleSpec
	Content map[string]string // relative path → markdown content
	Nodes   []Node
	Units   []Unit
}

// Unit is one entry of a units file, as flow_render_pipeline.md "Data
// Shapes" names it: its kind, its text and its kind's fields, attached to
// its owner and indexed by id. Fields is the entry's full raw decoded JSON
// object, so a kind's own fields (a term's label, a data unit's lang, ...)
// reach a renderer without a Go field per kind — the same non-lossy
// envelope Node.Fields gives a declaration. A unit is a node of type
// "claim" in the JSON graph with one edge to its owner; it reaches no DOT
// output, and markdown shows its text, never its id.
//
// TODO(bead:spexmachina-ooeu.11): JSONRenderer — emit each unit as a "claim"
// node carrying its kind, text and fields, with one edge to its owner.
// TODO(bead:spexmachina-ooeu.14): MarkdownRenderer — render unit text in
// place: ordered leaves' unit items, api slots, module-level units.
type Unit struct {
	ID     string
	Kind   string
	Text   string
	Owner  string // identity hash of the single declaration the unit belongs to
	Module string // owning module's name; "" for a project unit
	Fields map[string]any
}

// ReadSpec reads and parses the spec directory into a SpecGraph.
func ReadSpec(specDir string) (*SpecGraph, error) {
	projPath := filepath.Join(specDir, "project.json")
	projData, err := os.ReadFile(projPath)
	if err != nil {
		return nil, fmt.Errorf("render: read %s: %w", projPath, err)
	}

	var proj schema.Project
	if err := json.Unmarshal(projData, &proj); err != nil {
		return nil, fmt.Errorf("render: parse %s: %w", projPath, err)
	}

	// The profile is resolved once, here, as part of reading the spec
	// directory: SpecReader is the pipeline's sole reader (see
	// flow_render_pipeline.md "SpecReader then runs once"), so a malformed
	// profile.json surfaces as one failure alongside a malformed
	// project.json rather than as a separate pre-flight step or a cascade
	// once individual node-type lookups start failing downstream.
	profile, err := schema.ResolveProfile(specDir)
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}

	rawProj, err := rawTopLevelFields(projData)
	if err != nil {
		return nil, fmt.Errorf("render: parse %s: %w", projPath, err)
	}
	projectNodes, err := nodesForScope(rawProj, profile, "project", "")
	if err != nil {
		return nil, fmt.Errorf("render: parse %s: %w", projPath, err)
	}

	// Content is collected off the generic project node list, the same way
	// a module's is below: a profile-declared project-scoped type carrying
	// a non-empty "content" path gets its leaf read here, resolved against
	// specDir, so it is not invisible to every format for want of a reader.
	projectContent := make(map[string]string)
	for _, n := range projectNodes {
		if n.Content == "" {
			continue
		}
		if _, ok := projectContent[n.Content]; ok {
			continue
		}
		contentPath := filepath.Join(specDir, n.Content)
		data, err := os.ReadFile(contentPath)
		if err != nil {
			return nil, fmt.Errorf("render: read content %s (project): %w", contentPath, err)
		}
		projectContent[n.Content] = string(data)
	}

	graph := &SpecGraph{
		Project:      proj,
		Profile:      profile,
		ProjectNodes: projectNodes,
		Content:      projectContent,
		UnitsByID:    make(map[string]*Unit),
	}

	// Units are authored spec like project.json: the project's units file
	// sits beside it, its name read from the resolved profile.
	graph.Units, err = readUnitsFile(filepath.Join(specDir, profile.UnitsFileName()), profile, "", "project")
	if err != nil {
		return nil, err
	}

	for _, mod := range proj.Modules {
		modDir := filepath.Join(specDir, mod.Path)
		modPath := filepath.Join(modDir, "module.json")

		modData, err := os.ReadFile(modPath)
		if err != nil {
			return nil, fmt.Errorf("render: read module %q (%s): %w", mod.Name, modPath, err)
		}

		var spec schema.ModuleSpec
		if err := json.Unmarshal(modData, &spec); err != nil {
			return nil, fmt.Errorf("render: parse module %q (%s): %w", mod.Name, modPath, err)
		}

		rawMod, err := rawTopLevelFields(modData)
		if err != nil {
			return nil, fmt.Errorf("render: parse module %q (%s): %w", mod.Name, modPath, err)
		}
		nodes, err := nodesForScope(rawMod, profile, "module", mod.Name)
		if err != nil {
			return nil, fmt.Errorf("render: parse module %q (%s): %w", mod.Name, modPath, err)
		}

		// Content is collected off the generic node list, not a fixed
		// per-type field walk: any profile-declared type carrying a
		// non-empty "content" path — built-in or not — gets its leaf
		// read here, the one place the pipeline touches disk for it.
		content := make(map[string]string)
		for _, n := range nodes {
			if n.Content == "" {
				continue
			}
			if _, ok := content[n.Content]; ok {
				continue
			}
			contentPath := filepath.Join(modDir, n.Content)
			data, err := os.ReadFile(contentPath)
			if err != nil {
				return nil, fmt.Errorf("render: read content %s (module %q): %w", contentPath, mod.Name, err)
			}
			content[n.Content] = string(data)
		}

		units, err := readUnitsFile(filepath.Join(modDir, profile.UnitsFileName()), profile, mod.Name, fmt.Sprintf("module %q", mod.Name))
		if err != nil {
			return nil, err
		}

		graph.Modules = append(graph.Modules, ModuleGraph{
			Module:  mod,
			Spec:    spec,
			Content: content,
			Nodes:   nodes,
			Units:   units,
		})
	}

	// Index every unit, project and module, by id. The slices are final
	// here, so each pointer addresses the unit as the graph holds it; the
	// first of two units sharing an id keeps the entry — duplicate ids are
	// the validator's finding, not a read failure.
	for i := range graph.Units {
		indexUnit(graph.UnitsByID, &graph.Units[i])
	}
	for m := range graph.Modules {
		for i := range graph.Modules[m].Units {
			indexUnit(graph.UnitsByID, &graph.Modules[m].Units[i])
		}
	}

	return graph, nil
}

func indexUnit(byID map[string]*Unit, u *Unit) {
	if _, ok := byID[u.ID]; !ok {
		byID[u.ID] = u
	}
}

// readUnitsFile reads one units file into its units, in file order, each
// stamped with the owning module's name ("" for the project). A profile that
// declares no units file, or a file that is absent, yields no units; a file
// that cannot be read or parsed fails the whole read, naming the file and the
// scope (project, or the module by name).
func readUnitsFile(path string, profile *schema.Profile, moduleName, scope string) ([]Unit, error) {
	if profile.UnitsFile == nil {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("render: read units %s (%s): %w", path, scope, err)
	}
	var doc struct {
		Units []map[string]any `json:"units"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("render: parse units %s (%s): %w", path, scope, err)
	}
	units := make([]Unit, 0, len(doc.Units))
	for _, entry := range doc.Units {
		kind := str(entry, "kind")
		if kind == "" {
			kind = "statement"
		}
		units = append(units, Unit{
			ID:     str(entry, "id"),
			Kind:   kind,
			Text:   str(entry, "text"),
			Owner:  str(entry, "owner"),
			Module: moduleName,
			Fields: entry,
		})
	}
	return units, nil
}
