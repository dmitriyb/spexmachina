package render

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/dmitriyb/spexmachina/schema"
)

// unitView is what the markdown renderer reads units through: the units by
// id and by owner, the names of the nodes a sentence may link, and the
// profile's declarations that shape a unit's rendering (which types are
// ordered, which slots an api's units fill). It is built once from the graph
// SpecReader parsed — every byte it holds was already read into that graph —
// so the renderer opens no file of its own.
type unitView struct {
	byID    map[string]*Unit
	byOwner map[string][]*Unit // owner id → owned units, in units-file order
	names   map[string]string  // id → name of every node a sentence may link
	ordered map[string]bool    // node type name → the type's leaf is a unit order
	slots   []string           // the api type's slots, in profile order
}

// newUnitView indexes spec's units and declarations for rendering. Names are
// scanned off the declarations the graph holds — it carries no by-id index
// over them — and kept apart from the units, which the graph does index.
func newUnitView(spec *SpecGraph) *unitView {
	v := &unitView{
		byID:    spec.UnitsByID,
		byOwner: make(map[string][]*Unit),
		names:   make(map[string]string),
		ordered: make(map[string]bool),
	}
	if v.byID == nil {
		v.byID = make(map[string]*Unit)
	}
	for i := range spec.Units {
		u := &spec.Units[i]
		v.byOwner[u.Owner] = append(v.byOwner[u.Owner], u)
	}
	v.names[schema.IdentityHash("project", spec.Project.Name)] = spec.Project.Name
	for _, n := range spec.ProjectNodes {
		v.names[n.ID] = n.Name
	}
	for m := range spec.Modules {
		mg := &spec.Modules[m]
		v.names[mg.Module.ID] = mg.Module.Name
		for i := range mg.Units {
			u := &mg.Units[i]
			v.byOwner[u.Owner] = append(v.byOwner[u.Owner], u)
		}
		for _, n := range mg.Nodes {
			v.names[n.ID] = n.Name
		}
	}
	if p := spec.Profile; p != nil {
		for _, nt := range p.NodeTypes {
			if nt.Ordered {
				v.ordered[nt.Name] = true
			}
			if nt.Name == "api" {
				v.slots = nt.Slots
			}
		}
	}
	return v
}

var (
	// linkRE matches one bracket link: [[<id>]] or [[<id>|<label>]].
	linkRE = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]*))?\]\]`)
	// unitItemRE matches a list line holding only a link to a unit.
	unitItemRE = regexp.MustCompile(`^(\s*)[-*] \[\[([^\]|]+)(?:\|[^\]]*)?\]\]\s*$`)
	// bulletRE matches any list line.
	bulletRE = regexp.MustCompile(`^(\s*)[-*] (.*)$`)
	// trailingListRE matches a sentence ending in an em dash and a list of
	// links — the shape of a rationale's or a step's trailing list.
	trailingListRE = regexp.MustCompile(`(?s)^(.*\S)\s+—\s+((?:\[\[[^\]]+\]\](?:,\s*)?)+)\s*$`)
)

// resolveLinks rewrites every link inside a sentence as words: a term's or an
// exit code's `label`, a named node's name. Anything else a link can name is
// not meant to sit inside a sentence; it falls back to the link's own display
// text, then to the bare id, so the bracket syntax never reaches the reader.
func (v *unitView) resolveLinks(s string) string {
	return linkRE.ReplaceAllStringFunc(s, func(m string) string {
		sub := linkRE.FindStringSubmatch(m)
		id, display := sub[1], sub[2]
		if u, ok := v.byID[id]; ok {
			if label := str(u.Fields, "label"); label != "" {
				return label
			}
			if display != "" {
				return display
			}
			return u.Text
		}
		if name, ok := v.names[id]; ok {
			return name
		}
		if display != "" {
			return display
		}
		return id
	})
}

// linkedText is the text a list item stands for: a unit's text, or a named
// node's name.
func (v *unitView) linkedText(id string) string {
	if u, ok := v.byID[id]; ok {
		return v.resolveLinks(u.Text)
	}
	if name, ok := v.names[id]; ok {
		return name
	}
	return id
}

// writeItem writes one sentence as a list item at indent, its continuation
// lines aligned beneath it. A trailing " — <links>" list is rendered apart
// from the sentence, as a nested list holding each listed unit's text.
func (v *unitView) writeItem(w io.Writer, indent, text string) {
	var listed []string
	if m := trailingListRE.FindStringSubmatch(text); m != nil {
		text = m[1]
		for _, l := range linkRE.FindAllStringSubmatch(m[2], -1) {
			listed = append(listed, l[1])
		}
	}
	fmt.Fprintf(w, "%s- %s\n", indent, indentContinuation(v.resolveLinks(text), indent+"  "))
	for _, id := range listed {
		fmt.Fprintf(w, "%s  - %s\n", indent, indentContinuation(v.linkedText(id), indent+"    "))
	}
}

// writeUnit writes one unit at indent: its text as a list item, or — for a
// data unit — verbatim in a fence carrying its lang.
func (v *unitView) writeUnit(w io.Writer, indent string, u *Unit) {
	if u.Kind == "data" {
		fmt.Fprintf(w, "%s```%s\n", indent, str(u.Fields, "lang"))
		for _, line := range strings.Split(strings.TrimRight(u.Text, "\n"), "\n") {
			if line == "" {
				fmt.Fprintf(w, "\n")
				continue
			}
			fmt.Fprintf(w, "%s%s\n", indent, line)
		}
		fmt.Fprintf(w, "%s```\n", indent)
		return
	}
	v.writeItem(w, indent, u.Text)
}

// writeOwned writes the units owner owns, in units-file order, at indent.
func (v *unitView) writeOwned(w io.Writer, indent, ownerID string) {
	for _, u := range v.byOwner[ownerID] {
		v.writeUnit(w, indent, u)
	}
}

// writeOwnedBlock writes a node's own units followed by a blank line, or
// nothing when it owns none — a project's or a module's units under its
// description.
func (v *unitView) writeOwnedBlock(w io.Writer, ownerID string) {
	if len(v.byOwner[ownerID]) == 0 {
		return
	}
	v.writeOwned(w, "", ownerID)
	fmt.Fprintf(w, "\n")
}

// writeSlots writes an api's owned units grouped by slot, in the profile's
// slot order, each group a nested list under its slot's name. A unit whose
// slot the profile does not declare follows the groups ungrouped.
func (v *unitView) writeSlots(w io.Writer, indent, apiID string) {
	owned := v.byOwner[apiID]
	if len(owned) == 0 {
		return
	}
	for _, slot := range v.slots {
		first := true
		for _, u := range owned {
			if str(u.Fields, "slot") != slot {
				continue
			}
			if first {
				fmt.Fprintf(w, "%s- %s\n", indent, slot)
				first = false
			}
			v.writeUnit(w, indent+"  ", u)
		}
	}
	for _, u := range owned {
		if !slices.Contains(v.slots, str(u.Fields, "slot")) {
			v.writeUnit(w, indent, u)
		}
	}
}

// expandLeaf turns an ordered owner's leaf into text: each unit item — a list
// line holding only a link to a unit — is replaced by that unit's text, each
// step is written as authored with its links resolved, every other line
// (headings, subheadings) stays. Fenced blocks pass through untouched.
func (v *unitView) expandLeaf(content string) string {
	var b strings.Builder
	inFence := false
	for i, line := range strings.Split(content, "\n") {
		if i > 0 {
			b.WriteString("\n")
		}
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			b.WriteString(line)
			continue
		}
		if inFence || !strings.Contains(line, "[[") {
			b.WriteString(line)
			continue
		}
		if m := unitItemRE.FindStringSubmatch(line); m != nil {
			if u, ok := v.byID[m[2]]; ok {
				var item strings.Builder
				v.writeUnit(&item, m[1], u)
				b.WriteString(strings.TrimSuffix(item.String(), "\n"))
				continue
			}
		}
		if m := bulletRE.FindStringSubmatch(line); m != nil {
			var item strings.Builder
			v.writeItem(&item, m[1], m[2])
			b.WriteString(strings.TrimSuffix(item.String(), "\n"))
			continue
		}
		b.WriteString(v.resolveLinks(line))
	}
	return b.String()
}

// indentContinuation indents every line after the first of s by indent, so a
// multi-line text stays inside its list item.
func indentContinuation(s, indent string) string {
	lines := strings.Split(s, "\n")
	for i := 1; i < len(lines); i++ {
		if lines[i] != "" {
			lines[i] = indent + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}

// Bundle is one node's subgraph, as `spex map context --render` hands it to
// the renderer: the node, its requirements, the units they own and the units
// its leaf lists. Content is the node's leaf, already read — "" for a
// requirement or an api, which have none. Expand says whether the leaf is
// expanded to text: it is for an ordered type in a module that carries a
// units file, and otherwise the leaf stays as authored. Units holds every
// unit the bundle may name by id, and Names the nodes a sentence may link,
// each by id.
type Bundle struct {
	Node         Node
	Content      string
	Expand       bool
	Requirements []Node
	Units        []Unit
	Names        map[string]string
	Slots        []string // the api type's slots, in profile order
}

// RenderBundle writes one node's bundle as markdown. It opens with the node's
// own heading, not the project's: a leaf's own `#` heading, or — for a
// requirement or an api, which have no leaf — a `#` heading carrying the
// node's name. A requirement's bundle is its line and the statements and
// rationale it owns; an api's is its line and its units by slot; a node with
// a leaf is that leaf — expanded to text when b.Expand is set (an ordered type
// in a module that carries a units file), otherwise inlined as authored — then
// the requirements it implements with the units they own. Output is
// deterministic and opens no file.
func RenderBundle(b *Bundle, w io.Writer) error {
	v := &unitView{
		byID:    make(map[string]*Unit, len(b.Units)),
		byOwner: make(map[string][]*Unit),
		names:   b.Names,
		ordered: map[string]bool{},
		slots:   b.Slots,
	}
	if v.names == nil {
		v.names = map[string]string{}
	}
	for i := range b.Units {
		u := &b.Units[i]
		if _, ok := v.byID[u.ID]; !ok {
			v.byID[u.ID] = u
		}
		v.byOwner[u.Owner] = append(v.byOwner[u.Owner], u)
	}

	switch {
	case b.Content != "":
		content := b.Content
		if b.Expand {
			content = v.expandLeaf(content)
		}
		fmt.Fprintf(w, "%s\n", content)
	case b.Node.Type == "api":
		fmt.Fprintf(w, "# %s\n\n", b.Node.Name)
		writeAPILine(w, b.Node)
		v.writeSlots(w, "  ", b.Node.ID)
		fmt.Fprintf(w, "\n")
	default:
		fmt.Fprintf(w, "# %s\n\n", b.Node.Name)
		writeBundleRequirement(w, v, b.Node)
		fmt.Fprintf(w, "\n")
	}

	if len(b.Requirements) > 0 && b.Node.Type != "requirement" {
		fmt.Fprintf(w, "## Requirements\n\n")
		for _, r := range b.Requirements {
			writeBundleRequirement(w, v, r)
		}
		fmt.Fprintf(w, "\n")
	}
	return nil
}

// writeBundleRequirement writes a requirement's line and the units it owns.
// A bundle holds no group, so the line carries no positional FR/NFR label.
func writeBundleRequirement(w io.Writer, v *unitView, r Node) {
	fmt.Fprintf(w, "- %s", r.Name)
	if r.Description != "" {
		fmt.Fprintf(w, " — %s", r.Description)
	}
	fmt.Fprintf(w, "\n")
	v.writeOwned(w, "  ", r.ID)
}

// NewBundle assembles the subgraph for the node with the given id in the
// named module of spec: the node, its content leaf, the requirements it
// implements, and every unit of the graph (so a leaf item naming a unit of
// another module resolves). It reports false when the module or node is not
// in the graph. The project's units are in reach everywhere.
func NewBundle(spec *SpecGraph, moduleName, nodeID string) (*Bundle, bool) {
	var mg *ModuleGraph
	for i := range spec.Modules {
		if spec.Modules[i].Module.Name == moduleName {
			mg = &spec.Modules[i]
		}
	}
	if mg == nil {
		return nil, false
	}
	idx := slices.IndexFunc(mg.Nodes, func(n Node) bool { return n.ID == nodeID })
	if idx < 0 {
		return nil, false
	}
	node := mg.Nodes[idx]
	return newBundle(spec, node, mg.Content[node.Content], len(mg.Units) > 0, mg.Nodes), true
}

// NewProjectBundle assembles the subgraph for the project-scoped node with
// the given id — a project requirement, for one: the node, its content leaf
// (read from the graph's project Content), the project requirements it
// implements, and every unit of the graph. It reports false when the project
// holds no such node.
func NewProjectBundle(spec *SpecGraph, nodeID string) (*Bundle, bool) {
	idx := slices.IndexFunc(spec.ProjectNodes, func(n Node) bool { return n.ID == nodeID })
	if idx < 0 {
		return nil, false
	}
	node := spec.ProjectNodes[idx]
	return newBundle(spec, node, spec.Content[node.Content], len(spec.Units) > 0, spec.ProjectNodes), true
}

// newBundle is the shared assembly: the node, its already-read leaf, whether
// its scope carries a units file, and the scope's nodes its implements edges
// resolve against.
func newBundle(spec *SpecGraph, node Node, content string, hasUnits bool, scope []Node) *Bundle {
	uv := newUnitView(spec)
	b := &Bundle{
		Node:    node,
		Content: content,
		Expand:  uv.ordered[node.Type] && hasUnits,
		Names:   uv.names,
	}
	if spec.Profile != nil {
		for _, nt := range spec.Profile.NodeTypes {
			if nt.Name == "api" {
				b.Slots = nt.Slots
			}
		}
	}
	for _, id := range node.Edges["implements"] {
		for _, n := range scope {
			if n.ID == id && n.Type == "requirement" {
				b.Requirements = append(b.Requirements, n)
			}
		}
	}
	b.Units = append(b.Units, spec.Units...)
	for _, m := range spec.Modules {
		b.Units = append(b.Units, m.Units...)
	}
	return b
}
