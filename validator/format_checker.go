package validator

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/dmitriyb/spexmachina/schema"
)

// CheckFormat is the `format` check of `spex validate`: it holds every module
// that carries a units file, and the project when it carries one, to format
// v1 — every statement, rationale, code block, term and exit code a unit with
// one owner, every ordered owner's leaf the order of its units. A module
// without a units file is not read at all, so an unmigrated spec validates
// exactly as it did before the check existed.
//
// It returns the refusals, each an ordinary validation entry whose message
// opens with the rule that refused (dangling, label, retired, path, unlinked,
// collision, exitvalue, duplicate, owner, fields, order, inline, step-ref,
// data-dup, reach), quotes the offending text and ends with the fix, and the
// near-duplicate disclosure notes, which never touch the exit status. It
// writes nothing.
func CheckFormat(specDir string) ([]ValidationError, []ValidationNote) {
	return CheckFormatFS(os.DirFS(specDir))
}

// CheckFormatFS is CheckFormat's in-memory-tree counterpart.
func CheckFormatFS(fsys fs.FS) ([]ValidationError, []ValidationNote) {
	c := &formatChecker{fsys: fsys, nodes: map[string]*fnode{}}
	if !c.load() {
		return c.errs, nil
	}
	c.checkProject()
	for _, m := range c.mods {
		if m.bound {
			c.checkModule(m)
		}
	}
	c.checkCollisions()
	return c.errs, c.similarityNotes()
}

// fnode is one named node of the spec as the check sees it: a declared
// node, a module, the project or a unit.
type fnode struct {
	id      string
	name    string
	typ     string // declared type name, "module", "project", or the unit type
	module  string // owning module's name; "" for the project's level
	bound   bool   // lives in a bound module (or a bound project)
	retired []string
	desc    string
	content string
	def     *schema.NodeType
	unit    *funit
	loc     string // path locating the node in its file
}

// funit is one unit read from a units file.
type funit struct {
	id, owner, kind, text string
	fields                map[string]json.RawMessage
	module                string
	file                  string
	node                  *fnode
}

// fmodule is one module of project.json with what the check reads of it.
type fmodule struct {
	name, id, dir string
	requires      map[string]bool
	bound         bool
	units         []*funit
	nodes         []*fnode // module.json nodes, declaration order
	desc          string
	loaded        bool
}

type formatChecker struct {
	fsys    fs.FS
	profile *schema.Profile
	project schema.Project
	mods    []*fmodule // sorted by name
	byName  map[string]*fmodule
	byID    map[string]*fmodule

	projectBound bool
	projectID    string
	projectUnits []*funit
	projectNodes []*fnode

	nodes map[string]*fnode // every node by id, first declaration wins

	// declared vocabulary of the bound nodes
	named   map[string]string // name or label → id, for the unlinked rule
	allName map[string]bool   // every declared name or label, case kept
	retired map[string]string // lowercased retired form → declaring node id

	exitSeen map[string]string // exit code value → first unit id

	errs []ValidationError
}

func (c *formatChecker) add(rule, loc, format string, args ...any) {
	c.errs = append(c.errs, ValidationError{
		Check:    "format",
		Severity: "error",
		Path:     loc,
		Message:  rule + " " + fmt.Sprintf(format, args...),
	})
}

// load reads the project, the profile and every node and unit the rules
// resolve against. It reports false when the check cannot proceed — the
// load failure is then already in c.errs under this check's name.
func (c *formatChecker) load() bool {
	profile, err := schema.ResolveProfileFS(c.fsys)
	if err != nil {
		c.errs = append(c.errs, ValidationError{Check: "format", Severity: "error", Path: "profile.json", Message: err.Error()})
		return false
	}
	c.profile = profile
	if profile.UnitsFile == nil {
		return false
	}
	data, err := fs.ReadFile(c.fsys, "project.json")
	if err != nil {
		c.errs = append(c.errs, ValidationError{Check: "format", Severity: "error", Path: "project.json", Message: fmt.Sprintf("read file: %s", err)})
		return false
	}
	if err := json.Unmarshal(data, &c.project); err != nil {
		c.errs = append(c.errs, ValidationError{Check: "format", Severity: "error", Path: "project.json", Message: fmt.Sprintf("parse JSON: %s", err)})
		return false
	}
	file := profile.UnitsFileName()
	c.projectID = schema.IdentityHash("project", c.project.Name)
	c.byName = map[string]*fmodule{}
	c.byID = map[string]*fmodule{}
	c.named = map[string]string{}
	c.allName = map[string]bool{}
	c.retired = map[string]string{}
	c.exitSeen = map[string]string{}

	for _, pm := range c.project.Modules {
		m := &fmodule{name: pm.Name, id: pm.ID, dir: pm.Path, requires: map[string]bool{}}
		for _, r := range pm.RequiresModule {
			m.requires[r] = true
		}
		_, ferr := fs.ReadFile(c.fsys, path.Join(pm.Path, file))
		m.bound = ferr == nil
		c.mods = append(c.mods, m)
		c.byName[m.name] = m
		c.byID[m.id] = m
	}
	slices.SortFunc(c.mods, func(a, b *fmodule) int { return strings.Compare(a.name, b.name) })

	_, perr := fs.ReadFile(c.fsys, file)
	c.projectBound = perr == nil
	if !c.projectBound {
		anyBound := false
		for _, m := range c.mods {
			anyBound = anyBound || m.bound
		}
		if !anyBound {
			return false
		}
	}

	c.declare(&fnode{id: c.projectID, name: c.project.Name, typ: "project", bound: c.projectBound, loc: "project.json"})
	for _, m := range c.mods {
		c.declare(&fnode{id: m.id, name: m.name, typ: "module", module: m.name, bound: m.bound, loc: "project.json"})
	}

	// Project-scoped nodes, then each module's, from the raw arrays the
	// profile's plural keys name.
	if pdoc, err := readDoc(c.fsys, "project.json"); err == nil {
		for i := range c.profile.NodeTypes {
			nt := &c.profile.NodeTypes[i]
			if nt.Scope != "project" || profile.IsUnitType(nt.Name) {
				continue
			}
			for _, e := range docEntries(pdoc, nt.PluralKey) {
				n := c.entryNode(e, nt, "", c.projectBound, "project.json", nt.PluralKey)
				c.projectNodes = append(c.projectNodes, n)
				c.declare(n)
			}
		}
	}
	for _, m := range c.mods {
		modFile := path.Join(m.dir, "module.json")
		mdoc, err := readDoc(c.fsys, modFile)
		if err != nil {
			if m.bound {
				c.errs = append(c.errs, ValidationError{Check: "format", Severity: "error", Path: modFile, Message: err.Error()})
			}
			continue
		}
		m.loaded = true
		m.desc = rawString(mdoc["description"])
		for i := range c.profile.NodeTypes {
			nt := &c.profile.NodeTypes[i]
			if nt.Scope != "module" || profile.IsUnitType(nt.Name) {
				continue
			}
			for _, e := range docEntries(mdoc, nt.PluralKey) {
				n := c.entryNode(e, nt, m.name, m.bound, modFile, nt.PluralKey)
				m.nodes = append(m.nodes, n)
				c.declare(n)
			}
		}
	}

	// Units: the project's first, then each bound module's in name order.
	if c.projectBound {
		c.projectUnits = c.readUnits(file, "")
	}
	for _, m := range c.mods {
		if m.bound {
			m.units = c.readUnits(path.Join(m.dir, file), m.name)
		}
	}
	return true
}

// declare registers a node; the first declaration of an id wins the lookup.
// A later declaration of a module or project node, in a bound file, is
// reported here as a `duplicate`; a unit's repeated id is reported by readUnits
// before it reaches declare. Between the two, an id declared twice anywhere in
// a bound file is refused once.
func (c *formatChecker) declare(n *fnode) {
	if prev, dup := c.nodes[n.id]; dup {
		if n.bound && n.id != "" {
			c.add("duplicate", n.loc,
				"%s %s is declared twice: %q is already declared at %s; fix: draw a new token for the later node, as `spex node add` does",
				n.typ, n.id, n.id, prev.loc)
		}
		return
	}
	c.nodes[n.id] = n
	if !n.bound {
		return
	}
	for _, r := range n.retired {
		if r = strings.TrimSpace(r); r != "" {
			c.retired[strings.ToLower(r)] = n.id
		}
	}
	if n.unit == nil && n.name != "" && n.typ != "project" && n.typ != "module" {
		c.allName[n.name] = true
	}
	if n.unit != nil {
		if label := rawString(n.unit.fields["label"]); label != "" {
			c.allName[label] = true
		}
	}
}

func (c *formatChecker) entryNode(e map[string]json.RawMessage, nt *schema.NodeType, module string, bound bool, file, plural string) *fnode {
	n := &fnode{
		id:      rawString(e["id"]),
		name:    rawString(e["name"]),
		typ:     nt.Name,
		module:  module,
		bound:   bound,
		desc:    rawString(e["description"]),
		content: rawString(e["content"]),
		def:     nt,
	}
	n.loc = fmt.Sprintf("%s:/%s/%s", file, plural, n.id)
	n.retired = rawStrings(e["retired"])
	if bound && n.name != "" && nt.NameDeclarable {
		c.named[n.name] = n.id
	}
	return n
}

// readUnits reads one units file leniently — a file that failed schema
// conformance contributes the units it could still read — and registers each
// unit as a node.
func (c *formatChecker) readUnits(file, module string) []*funit {
	data, err := fs.ReadFile(c.fsys, file)
	if err != nil {
		return nil
	}
	var top struct {
		Units []json.RawMessage `json:"units"`
	}
	if json.Unmarshal(data, &top) != nil {
		return nil
	}
	var out []*funit
	for _, raw := range top.Units {
		var f map[string]json.RawMessage
		if json.Unmarshal(raw, &f) != nil {
			continue
		}
		u := &funit{
			id:     rawString(f["id"]),
			owner:  rawString(f["owner"]),
			kind:   rawString(f["kind"]),
			text:   rawString(f["text"]),
			fields: f,
			module: module,
			file:   file,
		}
		if u.kind == "" {
			u.kind = "statement"
		}
		u.node = &fnode{
			id: u.id, name: rawString(f["name"]), typ: c.profile.UnitTypeName(), module: module,
			bound: true, retired: rawStrings(f["retired"]), unit: u,
			loc: fmt.Sprintf("%s:/units/%s", file, u.id),
		}
		out = append(out, u)
		if prev, dup := c.nodes[u.id]; dup {
			c.add("duplicate", u.node.loc,
				"unit %s is declared twice: %q is already declared at %s; fix: draw a new token for the later unit, as `spex node add --type %s` does",
				u.id, u.id, prev.loc, c.profile.UnitTypeName())
			continue
		}
		c.declare(u.node)
		if label := rawString(f["label"]); label != "" && (u.kind == "term" || u.kind == "exit_code") {
			c.named[label] = u.id
		}
	}
	return out
}

func readDoc(fsys fs.FS, file string) (map[string]json.RawMessage, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return doc, nil
}

func docEntries(doc map[string]json.RawMessage, key string) []map[string]json.RawMessage {
	var arr []json.RawMessage
	if json.Unmarshal(doc[key], &arr) != nil {
		return nil
	}
	var out []map[string]json.RawMessage
	for _, raw := range arr {
		var e map[string]json.RawMessage
		if json.Unmarshal(raw, &e) == nil {
			out = append(out, e)
		}
	}
	return out
}

func rawString(r json.RawMessage) string {
	var s string
	_ = json.Unmarshal(r, &s)
	return s
}

func rawStrings(r json.RawMessage) []string {
	var s []string
	_ = json.Unmarshal(r, &s)
	return s
}

// has reports whether a unit carries field: present, and not null, empty
// text or an empty list. An integer value of 0 is present.
func (u *funit) has(field string) bool {
	r, ok := u.fields[field]
	if !ok {
		return false
	}
	switch s := strings.TrimSpace(string(r)); s {
	case "null", `""`, "[]":
		return false
	}
	return true
}

func (u *funit) str(field string) string { return rawString(u.fields[field]) }

// ---------------------------------------------------------------------------
// Rules over units, leaves and prose.

func (c *formatChecker) checkProject() {
	if !c.projectBound {
		return
	}
	for _, n := range c.projectNodes {
		c.prose(proseCtx{kind: proseDescription, loc: n.loc, subject: fmt.Sprintf("%s %s %q description", n.typ, n.id, n.name)}, n.desc)
	}
	c.checkUnits(c.projectUnits, "")
}

func (c *formatChecker) checkModule(m *fmodule) {
	if !m.loaded {
		return
	}
	modFile := path.Join(m.dir, "module.json")
	c.prose(proseCtx{kind: proseDescription, module: m.name, loc: modFile, subject: fmt.Sprintf("module %s description", m.name)}, m.desc)
	for _, n := range m.nodes {
		c.prose(proseCtx{kind: proseDescription, module: m.name, loc: n.loc, subject: fmt.Sprintf("%s %s %q description", n.typ, n.id, n.name)}, n.desc)
	}
	c.checkUnits(m.units, m.name)
	for _, n := range m.nodes {
		if n.def != nil && n.def.Ordered && n.content != "" {
			c.checkLeaf(m, n)
		}
	}
	c.checkDataDup(m)
}

// ownerScope reports whether owner lies within the scope of the units file
// that holds u: a module's unit is owned by that module or a node declared in
// it, a project unit by the project or a project-level node. A unit's owner is
// not a link, so requires_module grants it no reach.
func (c *formatChecker) ownerScope(u *funit, owner *fnode) bool {
	if u.module == "" {
		return owner.id == c.projectID || slices.ContainsFunc(c.projectNodes, func(n *fnode) bool { return n.id == owner.id })
	}
	m := c.byName[u.module]
	return m != nil && (owner.id == m.id || slices.ContainsFunc(m.nodes, func(n *fnode) bool { return n.id == owner.id }))
}

func (c *formatChecker) checkUnits(units []*funit, module string) {
	for _, u := range units {
		c.checkOwner(u)
		c.checkFields(u)
		if u.kind == "exit_code" && u.has("value") {
			v := strings.TrimSpace(string(u.fields["value"]))
			if first, seen := c.exitSeen[v]; seen && first != u.id {
				c.add("exitvalue", u.node.loc,
					"unit %s: exit code %q has value %s, which exit code %s already holds; fix: give the later code its own value",
					u.id, u.str("label"), v, first)
			} else if !seen {
				c.exitSeen[v] = u.id
			}
		}
		if u.kind == "data" {
			continue
		}
		kind := proseUnit
		if u.kind == "rationale" {
			kind = proseRationale
		}
		c.prose(proseCtx{kind: kind, module: module, loc: u.node.loc, subject: fmt.Sprintf("%s unit %s", u.kind, u.id), unlinked: true}, u.text)
	}
}

func (c *formatChecker) checkOwner(u *funit) {
	if u.owner == "" {
		c.add("owner", u.node.loc, "unit %s has no owner (text %q); fix: name the owner, or remove the unit", u.id, clip(u.text))
		return
	}
	owner, ok := c.nodes[u.owner]
	if !ok {
		c.add("owner", u.node.loc, "unit %s names owner %q, which is no node (text %q); fix: name the owner, or remove the unit", u.id, u.owner, clip(u.text))
		return
	}
	if c.ownerScope(u, owner) {
		return
	}
	held, want := "the project's units file", "the project or a project-level node"
	if u.module != "" {
		held, want = fmt.Sprintf("module %s's units file", u.module), fmt.Sprintf("module %s or a node declared in it", u.module)
	}
	home := "the project's units file"
	if owner.module != "" {
		home = fmt.Sprintf("module %s's units file", owner.module)
	}
	c.add("owner", u.node.loc,
		"unit %s names owner %q (%s %q), which lies outside the scope of %s, where a unit is owned by %s (text %q); fix: move the unit to %s",
		u.id, u.owner, owner.typ, owner.name, held, want, clip(u.text), home)
}

// fieldKinds is the format's pairing of a unit field to the kinds that carry
// it. The units file's schema declares every field any kind may carry; which
// kind requires or forbids which is decided here.
var fieldKinds = map[string][]string{
	"lang":    {"data"},
	"label":   {"term", "exit_code"},
	"value":   {"exit_code"},
	"retired": {"term"},
}

var requiredFields = map[string][]string{
	"data":      {"lang"},
	"term":      {"label"},
	"exit_code": {"label", "value"},
}

func (c *formatChecker) checkFields(u *funit) {
	for _, f := range requiredFields[u.kind] {
		if !u.has(f) {
			c.add("fields", u.node.loc, "unit %s of kind %s is missing %q (text %q); fix: add %q", u.id, u.kind, f, clip(u.text), f)
		}
	}
	for _, f := range []string{"lang", "label", "value", "retired"} {
		if u.has(f) && !slices.Contains(fieldKinds[f], u.kind) {
			c.add("fields", u.node.loc, "unit %s of kind %s carries %q, a field of kind %s (text %q); fix: remove %q",
				u.id, u.kind, f, strings.Join(fieldKinds[f], " or "), clip(u.text), f)
		}
	}
	owner := c.nodes[u.owner]
	if owner != nil && owner.def != nil && len(owner.def.Slots) > 0 {
		switch slot := u.str("slot"); {
		case slot == "":
			c.add("fields", u.node.loc, "unit %s is owned by %s %q without slot (text %q); fix: give it one of the slots %s", u.id, owner.typ, owner.name, clip(u.text), strings.Join(owner.def.Slots, ", "))
		case !slices.Contains(owner.def.Slots, slot):
			c.add("fields", u.node.loc, "unit %s is owned by %s %q with slot %q, which the %s type does not declare (text %q); fix: give it one of the slots %s", u.id, owner.typ, owner.name, slot, owner.typ, clip(u.text), strings.Join(owner.def.Slots, ", "))
		}
	}
	if u.kind == "exit_code" && u.owner != c.projectID {
		c.add("fields", u.node.loc, "unit %s: exit code %q is not owned by the project (owner %q); fix: move the exit code to the project", u.id, u.str("label"), u.owner)
	}
}

func (c *formatChecker) checkDataDup(m *fmodule) {
	seen := map[string]string{}
	for _, u := range m.units {
		if u.kind != "data" {
			continue
		}
		if first, ok := seen[u.text]; ok {
			c.add("data-dup", u.node.loc, "data unit %s repeats the text of data unit %s: %q; fix: list %s from this one's place and remove %s", u.id, first, clip(u.text), first, u.id)
			continue
		}
		seen[u.text] = u.id
	}
}

// checkCollisions refuses a declared name or label equal, case and a leading
// article aside, to another node's retired form.
func (c *formatChecker) checkCollisions() {
	type decl struct{ id, name, loc string }
	var decls []decl
	collect := func(n *fnode) {
		if n.unit != nil {
			if label := n.unit.str("label"); label != "" {
				decls = append(decls, decl{n.id, label, n.loc})
			}
			return
		}
		if n.name != "" && n.typ != "project" && n.typ != "module" {
			decls = append(decls, decl{n.id, n.name, n.loc})
		}
	}
	for _, n := range c.projectNodes {
		if n.bound {
			collect(n)
		}
	}
	for _, u := range c.projectUnits {
		collect(u.node)
	}
	for _, m := range c.mods {
		if !m.bound {
			continue
		}
		for _, n := range m.nodes {
			collect(n)
		}
		for _, u := range m.units {
			collect(u.node)
		}
	}
	retiredBy := map[string][]string{}
	for r, id := range c.retired {
		retiredBy[normalizeName(r)] = append(retiredBy[normalizeName(r)], id)
	}
	for _, d := range decls {
		ids := retiredBy[normalizeName(d.name)]
		slices.Sort(ids)
		for _, id := range slices.Compact(ids) {
			if id == d.id {
				continue
			}
			c.add("collision", d.loc, "%s %s is named %q, which is a retired form of node %s; fix: rename one of the two, or drop the retired form", c.nodes[d.id].typ, d.id, d.name, id)
		}
	}
}

// ---------------------------------------------------------------------------
// Leaves.

func (c *formatChecker) checkLeaf(m *fmodule, n *fnode) {
	leaf := path.Join(m.dir, n.content)
	data, err := fs.ReadFile(c.fsys, leaf)
	if err != nil {
		return // an unreadable leaf is the content check's to report
	}
	owned := map[string]bool{}
	var ownedOrder []string
	for _, u := range m.units {
		if u.owner == n.id {
			owned[u.id] = true
			ownedOrder = append(ownedOrder, u.id)
		}
	}
	listed := map[string]int{}

	sections := n.def.LeafSections
	section := -1 // index of the current valid section
	lastIdx := -1
	inStep := false
	subject := func(line int) string { return fmt.Sprintf("%s %q leaf %s line %d", n.typ, n.name, leaf, line) }

	for i, line := range strings.Split(string(data), "\n") {
		lineNo := i + 1
		loc := leaf // the leaf; the line travels in the message's subject
		if strings.TrimSpace(line) == "" {
			continue
		}
		if h := headingRE.FindStringSubmatch(line); h != nil {
			text := strings.TrimSpace(h[2])
			switch level := len(h[1]); {
			case level == 1:
			case level == 2:
				idx := slices.Index(sections, text)
				switch {
				case idx < 0:
					c.add("order", loc, "%s: level-two heading %q is not one of the %s sections (%s); fix: make the heading a ### subheading",
						subject(lineNo), line, n.typ, strings.Join(sections, ", "))
				case idx <= lastIdx:
					c.add("order", loc, "%s: heading %q is out of order, the %s sections run %s; fix: move the section into that order",
						subject(lineNo), line, n.typ, strings.Join(sections, ", "))
				default:
					lastIdx = idx
					section = idx
					inStep = slices.Contains(n.def.StepSections, text)
				}
			default:
				c.prose(proseCtx{kind: proseSubheading, module: m.name, loc: loc, subject: subject(lineNo)}, text)
			}
			continue
		}
		if mm := unitItemRE.FindStringSubmatch(line); mm != nil {
			id := mm[1]
			target, ok := c.nodes[id]
			switch {
			case !ok:
				c.add("dangling", loc, "%s: leaf item %q names no node; fix: link an existing id, or remove the link", subject(lineNo), line)
			case target.unit != nil:
				listed[id]++
				if owned[id] && listed[id] == 2 {
					c.add("order", leaf+"#"+id, "%s: unit %s is listed twice (second at %q); fix: list the unit once where it belongs", subject(lineNo), id, line)
				}
				c.checkReach(m.name, target, loc, subject(lineNo), line)
			default:
				c.step(m, n, loc, subject(lineNo), mm[1], line, inStep, section)
			}
			continue
		}
		if mm := stepRE.FindStringSubmatch(line); mm != nil {
			c.step(m, n, loc, subject(lineNo), mm[1], line, inStep, section)
			continue
		}
		c.add("order", loc, "%s: line %q is neither a unit, a step nor a subheading; fix: make the line a unit, with `spex node add --type %s`, so the leaf lists it as [[<id>]]", subject(lineNo), clip(line), c.profile.UnitTypeName())
	}

	for _, id := range ownedOrder {
		if listed[id] == 0 {
			u := c.nodes[id].unit
			c.add("order", u.node.loc, "unit %s (text %q) is owned by %s %q but its leaf %s does not list it; fix: list the unit once where it belongs, as - [[%s]]", id, clip(u.text), n.typ, n.name, leaf, id)
		}
	}
}

// step checks one leaf step: a `- ` line whose text holds at least one link
// and that sits in a section the type names as holding steps, then the text
// rules over it.
func (c *formatChecker) step(m *fmodule, n *fnode, loc, subject, text, line string, inStep bool, section int) {
	hasLink := false
	for _, s := range segmentProse(text) {
		if s.Kind == segLink {
			hasLink = true
		}
	}
	switch {
	case !hasLink:
		c.add("step-ref", loc, "%s: step %q holds no link; fix: link what the step acts on or checks, or make it a unit", subject, clip(line))
	case !inStep:
		where := "before the first section"
		if section >= 0 {
			where = fmt.Sprintf("under %q", n.def.LeafSections[section])
		}
		c.add("step-ref", loc, "%s: step %q sits %s, which the %s type does not name in step_sections (%s); fix: make the step a unit",
			subject, clip(line), where, n.typ, strings.Join(n.def.StepSections, ", "))
	}
	c.prose(proseCtx{kind: proseStep, module: m.name, loc: loc, subject: subject}, text)
}

// checkReach refuses a link or leaf item to a unit of another module that the
// linking module does not require; the project's units are in reach
// everywhere.
func (c *formatChecker) checkReach(module string, target *fnode, loc, subject, quote string) {
	if target.unit == nil || target.module == "" || target.module == module {
		return
	}
	if m := c.byName[module]; m != nil && m.requires[c.byName[target.module].id] {
		return
	}
	if module == "" {
		c.add("reach", loc, "%s: %q names unit %s of module %s, which the project level cannot reach; fix: state the fact without the link, or link a project unit",
			subject, clip(quote), target.id, target.module)
		return
	}
	c.add("reach", loc, "%s: %q names unit %s of module %s, which module %q does not require; fix: add %s to requires_module of %s, or state the fact without the link",
		subject, clip(quote), target.id, target.module, module, target.module, module)
}

// ---------------------------------------------------------------------------
// Text rules.

type proseKindT int

const (
	proseUnit proseKindT = iota
	proseRationale
	proseStep
	proseSubheading
	proseDescription
)

type proseCtx struct {
	kind     proseKindT
	module   string
	loc      string
	subject  string
	unlinked bool
}

// prose applies the text rules to one string of prose: dangling, label,
// inline and reach over its links, retired and path over its plain text, and
// — for a unit's text — unlinked.
func (c *formatChecker) prose(ctx proseCtx, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	body, list := text, ""
	if ctx.kind == proseRationale || ctx.kind == proseStep {
		b, _, l := splitTrailingList(text)
		body, list = b, l
	}
	for _, s := range segmentProse(body) {
		switch s.Kind {
		case segLink:
			c.link(ctx, s, true)
		case segPlain:
			c.plain(ctx, s.Text)
		}
	}
	if list != "" {
		for _, s := range segmentProse(list) {
			if s.Kind == segLink {
				c.link(ctx, s, false)
			}
		}
	}
}

func (c *formatChecker) link(ctx proseCtx, s proseSeg, inSentence bool) {
	target, ok := c.nodes[s.ID]
	if !ok {
		c.add("dangling", ctx.loc, "%s: link %q targets no node; fix: link an existing id, or remove the link", ctx.subject, s.Text)
		return
	}
	if u := target.unit; u != nil {
		if label := u.str("label"); s.HasDisp && label != "" && (u.kind == "term" || u.kind == "exit_code") && s.Display != label {
			c.add("label", ctx.loc, "%s: link %q carries label %q, but the %s's label is %q; fix: write [[%s|%s]], or drop the label",
				ctx.subject, s.Text, s.Display, u.kind, u.str("label"), s.ID, u.str("label"))
		}
		if inSentence && (u.kind == "statement" || u.kind == "rationale" || u.kind == "data") {
			c.add("inline", ctx.loc, "%s: link %q names a %s unit inside a sentence, where only named nodes may be linked; fix: write it in words, or, in a rationale or a step, move the link to the list after \" — \"",
				ctx.subject, s.Text, u.kind)
		}
	}
	c.checkReach(ctx.module, target, ctx.loc, ctx.subject, s.Text)
}

func (c *formatChecker) plain(ctx proseCtx, s string) {
	// retired: a declared retired form, case aside, unless written exactly as
	// a name.
	forms := make([]string, 0, len(c.retired))
	for r := range c.retired {
		forms = append(forms, r)
	}
	sort.Strings(forms)
	for _, r := range forms {
		for _, a := range findWordAll(s, r, true) {
			written := s[a : a+len(r)]
			if c.allName[written] {
				continue
			}
			c.add("retired", ctx.loc, "%s: %q is a retired form of node %s; fix: write the current name %q, or link the node",
				ctx.subject, written, c.retired[r], c.currentName(c.retired[r]))
		}
	}
	for _, p := range pathTokens(s) {
		c.add("path", ctx.loc, "%s: path %q is outside a code span; fix: put the path in a code span, as `%s`", ctx.subject, p, p)
	}
	if !ctx.unlinked {
		return
	}
	// unlinked: a declared name as a word, case kept, or any CamelCase word.
	type match struct {
		a, b int
		name string
	}
	var ms []match
	names := make([]string, 0, len(c.named))
	for n := range c.named {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})
	var taken []span
	for _, name := range names {
		for _, a := range findWordAll(s, name, false) {
			if overlaps(taken, a, a+len(name)) {
				continue
			}
			taken = append(taken, span{a, a + len(name)})
			ms = append(ms, match{a, a + len(name), name})
		}
	}
	for _, w := range wordTokens(s) {
		if isCamelCase(w.text) && !overlaps(taken, w.a, w.b) {
			ms = append(ms, match{w.a, w.b, w.text})
			taken = append(taken, span{w.a, w.b})
		}
	}
	slices.SortFunc(ms, func(x, y match) int { return x.a - y.a })
	for _, mt := range ms {
		if id, ok := c.named[mt.name]; ok {
			c.add("unlinked", ctx.loc, "%s: the name %q is written outside a link; fix: link the name, as [[%s]]", ctx.subject, mt.name, id)
		} else {
			c.add("unlinked", ctx.loc, "%s: the CamelCase word %q names no declared node; fix: it is misspelt, or must be declared as a component, api or term and linked", ctx.subject, mt.name)
		}
	}
}

func (c *formatChecker) currentName(id string) string {
	n := c.nodes[id]
	if n == nil {
		return id
	}
	if n.unit != nil {
		if l := n.unit.str("label"); l != "" {
			return l
		}
	}
	return n.name
}

func clip(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if r := []rune(s); len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

// ---------------------------------------------------------------------------
// Near-duplicate report.

// similarityNotes lists, per bound module in name order, every pair of units
// whose word-set Jaccard reaches the profile's threshold, and the module's
// pair count. Every unit is compared, whatever its kind.
func (c *formatChecker) similarityNotes() []ValidationNote {
	if c.profile == nil || c.mods == nil {
		return nil
	}
	threshold := c.profile.Similarity()
	var notes []ValidationNote
	for _, m := range c.mods {
		if !m.bound {
			continue
		}
		var cand []*funit
		var sets []map[string]bool
		for _, u := range m.units {
			cand = append(cand, u)
			sets = append(sets, wordSet(u.text))
		}
		pairs := 0
		for i := range cand {
			for j := i + 1; j < len(cand); j++ {
				if len(sets[i]) == 0 && len(sets[j]) == 0 {
					continue
				}
				if jc := jaccard(sets[i], sets[j]); jc >= threshold {
					pairs++
					notes = append(notes, ValidationNote{
						Type:    "near_duplicate",
						Message: fmt.Sprintf("module %s: units %s and %s share a word set (Jaccard %.2f, threshold %.2f): %q / %q", m.name, cand[i].id, cand[j].id, jc, threshold, clip(cand[i].text), clip(cand[j].text)),
						Related: []string{cand[i].id, cand[j].id},
					})
				}
			}
		}
		if pairs > 0 {
			notes = append(notes, ValidationNote{
				Type:    "near_duplicate_count",
				Message: fmt.Sprintf("module %s: %d unit pair(s) at or above similarity threshold %.2f", m.name, pairs, threshold),
				Related: []string{m.id},
			})
		}
	}
	return notes
}
