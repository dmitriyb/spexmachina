package schema

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
)

// NodeType declares one node type in the resolved profile's vocabulary: its
// name, the plural key naming its array property in project.json or
// module.json, whether it is project- or module-scoped, whether it requires
// a content leaf, its two per-type role flags, and the fields it carries
// beyond the fixed envelope. "requirement" is declared twice — once per
// scope — because the project-level and module-level requirement arrays
// carry different envelope constraints even though they share a type name
// and both trigger the completeness rules. A reference-kind field in Fields
// is the edge declaration: the separate "edges" section of the earlier
// profile format is unified into this list, so one declaration per field
// answers what the type may carry, what it may point at, and whether it
// counts as a semantic change. Comment becomes the composed $defs entry's
// own "$comment" — ComposeProjectSchema via ProjectNodeType.Comment for a
// project-scoped type, ComposeModuleSchema via ModuleNodeType.Comment for a
// module-scoped one — carried by the built-in requirement and api types on
// both scopes, empty (and so absent from the composed entry) on every other
// declared type.
// ContentPrefix and LeafSections are profile format version 2's two
// per-type declarations, valid only on a content-bearing type
// (RequiresContent): the filename prefix a node's conventional content path
// is built from, and the ordered "##" headings a leaf of that type
// carries. Both are pointers/nilable so resolution can tell "the document
// did not declare this" (nil) apart from "the document declared it empty"
// ([]string{} for LeafSections, an explicitly empty string for
// ContentPrefix) — the latter is a validation defect for ContentPrefix,
// while an empty LeafSections is legal ("empty when the type declares
// none"). finalize fills a nil value in with the default profile's own
// convention for a type it recognizes by (Scope, Name), so a document that
// omits them for a built-in type still resolves with the conventions this
// repository's own leaves already follow.
type NodeType struct {
	Name                string   `json:"name"`
	PluralKey           string   `json:"plural_key"`
	Scope               string   `json:"scope"` // "project" or "module"
	RequiresContent     bool     `json:"requires_content,omitempty"`
	CompletenessTrigger bool     `json:"completeness_trigger,omitempty"`
	NameDeclarable      bool     `json:"name_declarable,omitempty"`
	Fields              []Field  `json:"fields,omitempty"`
	Comment             string   `json:"comment,omitempty"`
	ContentPrefix       *string  `json:"content_prefix,omitempty"`
	LeafSections        []string `json:"leaf_sections"`
	// Ordered, StepSections and Slots are profile format version 3's
	// per-type unit declarations. Ordered marks a content-bearing type whose
	// leaf is the order of the units it owns and lists; StepSections names,
	// on an ordered type, the leaf sections (a subset of LeafSections) that
	// hold steps; Slots names, on a type without a content leaf, the named
	// sections its owned units fill.
	Ordered      bool     `json:"ordered,omitempty"`
	StepSections []string `json:"step_sections,omitempty"`
	Slots        []string `json:"slots,omitempty"`
}

// UnitsFile is profile format version 3's units file declaration: the node
// type that is the unit type together with the file — beside module.json
// and project.json — its nodes live in. The two are declared together so a
// consumer learns which declared type is the unit type from this
// declaration and never from a name it holds; the composition of
// project.json and module.json skips the type it names.
type UnitsFile struct {
	Type string `json:"type"`
	File string `json:"file"`
}

// Edge is a derived view of one legal edge kind: the reference-field name,
// the node types that declare it (From), and the node types it may point at
// (To). It is no longer part of the profile wire format — a reference-kind
// [Field] declared on a type is the edge declaration now — but every
// consumer written against the earlier edges section keeps working
// unchanged, since [Profile.Edges] is populated with an equivalent view
// once resolution succeeds. "module" is a legal From/To entry even though
// module is not a declarable node type: requires_module is the fixed
// interior-node concept a profile can never declare, so it is always
// present in this derived view regardless of what the profile says.
// CyclicFrom exempts one declaring type's occurrence of the edge kind from
// the DAG cycle check — 91270a8a2b57's per-field exemption flag, kept per
// declaring type since two types can declare a reference field of the same
// name with different Cyclic values (e.g. "uses" cyclic on data_flow but not
// on component); a name absent from the map, or mapped to false, is
// cycle-checked.
type Edge struct {
	Kind       string
	From       []string
	To         []string
	CyclicFrom map[string]bool
}

// CyclicForType reports whether fromType's own declaration of this edge kind
// is exempt from the DAG cycle check.
func (e Edge) CyclicForType(fromType string) bool {
	return e.CyclicFrom[fromType]
}

// CoverageChain declares one coverage rule: every node of CoveredType must
// be the target of at least one Edge-named field from some node of
// CoveringType — Edge names a reference-kind field declared on CoveringType
// (at CoveringScope, when given), exactly as it used to name a globally
// declared edge kind. The Scope fields disambiguate CoveredType/CoveringType
// only when the type name is shared across scopes (requirement); they are
// empty when the type has only one scope.
type CoverageChain struct {
	CoveredType   string `json:"covered_type"`
	CoveredScope  string `json:"covered_scope,omitempty"`
	Edge          string `json:"edge"`
	CoveringType  string `json:"covering_type"`
	CoveringScope string `json:"covering_scope,omitempty"`
}

// AbsorbDirections declares, for one node type, whether refresh may absorb
// an addition and whether it may absorb a removal without bead work.
type AbsorbDirections struct {
	Added   bool `json:"added"`
	Removed bool `json:"removed"`
}

// Profile is the resolved declaration of a project's spec vocabulary: the
// node types (with their fields, reference kinds included), and the graph
// rules — coverage chains, the plan-relevant set, the per-type impact-level
// mapping, and refresh's absorbable directions. It carries no behaviour —
// every consumer reads its own policy off this document rather than
// branching on type-name string literals.
//
// Edges and HashedFields are not part of the wire format: they are derived,
// once resolution succeeds, from the reference-kind and hash-participating
// fields NodeTypes declares. A profile document no longer authors an
// "edges" or "hashed_fields" section directly — declaring either as a
// top-level key is rejected as an unknown field, the same way any other
// pre-versioning document in the retired format is — but every package that
// reads Profile.Edges or Profile.HashedFields keeps working against these
// derived views unchanged.
type Profile struct {
	// ProfileVersion is nil when the field is absent from the document,
	// which means version 1 — the same as an explicit 1. A pointer is what
	// lets Validate tell an absent field apart from an explicit
	// "profile_version": 0, which is out of the supported range and must be
	// rejected rather than silently treated as absent.
	ProfileVersion *int                        `json:"profile_version,omitempty"`
	NodeTypes      []NodeType                  `json:"node_types"`
	CoverageChains []CoverageChain             `json:"coverage_chains"`
	PlanRelevant   []string                    `json:"plan_relevant"`
	ImpactLevels   map[string]string           `json:"impact_levels"`
	Absorbable     map[string]AbsorbDirections `json:"absorbable"`

	// UnitsFile and SimilarityThreshold are profile format version 3's two
	// project-wide unit declarations. UnitsFile is nil when none is declared
	// (a version 3 document may omit it: the project then declares no
	// units); SimilarityThreshold is the word-set Jaccard value, in 0 to 1,
	// at or above which the format check lists a unit pair — resolution
	// always supplies it, so a resolved profile's is never nil.
	UnitsFile           *UnitsFile `json:"units_file,omitempty"`
	SimilarityThreshold *float64   `json:"similarity_threshold,omitempty"`

	Edges        []Edge              `json:"-"`
	HashedFields map[string][]string `json:"-"`
}

// UnitTypeName returns the name of the declared unit type, read from the
// units file declaration, or "" when the profile declares no units file.
func (p *Profile) UnitTypeName() string {
	if p.UnitsFile == nil {
		return ""
	}
	return p.UnitsFile.Type
}

// UnitsFileName returns the file name a units file carries beside
// module.json and project.json, or "" when the profile declares none.
func (p *Profile) UnitsFileName() string {
	if p.UnitsFile == nil {
		return ""
	}
	return p.UnitsFile.File
}

// IsUnitType reports whether typeName is the unit type the units file
// declaration names.
func (p *Profile) IsUnitType(typeName string) bool {
	return p.UnitsFile != nil && p.UnitsFile.Type == typeName
}

// Similarity returns the similarity threshold: the word-set Jaccard value at
// or above which the format check's report lists a unit pair. A resolved
// profile always carries one; the zero value stands in only for a Profile
// built by hand rather than resolved.
func (p *Profile) Similarity() float64 {
	if p.SimilarityThreshold == nil {
		return 0
	}
	return *p.SimilarityThreshold
}

//go:embed defaultProfile.json
var defaultProfileFS embed.FS

// Supported profile format versions. Version 1 is the field-declaration
// format this contract ships; an absent profile_version means version 1.
// Version 2 adds the per-content-bearing-type ContentPrefix and
// LeafSections declarations; a version 1 document carrying either is
// malformed, the fix being to stamp profile_version 2. Version 3 adds the
// unit declarations — the any-type reference, the list-of-text field kind,
// ordered, step_sections, slots, the units file declaration and the
// similarity threshold; an earlier document carrying any is malformed, the
// fix being to stamp profile_version 3, and an earlier document omitting
// them resolves with the default profile's declarations filled in. A
// document declaring
// a version outside this range — or a pre-versioning document in the
// retired edges/hashed_fields format, which carries no profile_version at
// all and fails ordinary validation as malformed — is rejected before any
// other check runs.
const (
	minProfileVersion = 1
	maxProfileVersion = 3

	// unitDeclarationsVersion is the profile format version that introduced
	// the unit declarations.
	unitDeclarationsVersion = 3
)

// The spec format versions this binary supports, declared by project.json's
// spec_version field ([Project.SpecVersion]); an absent spec_version means
// version 1. Spec format version 1 carries one deliberate break: the
// requirement type's title field is renamed to name. Version 2 admits units
// files. The range is checked, not merely carried: a project.json declaring
// a version outside MinSpecVersion to MaxSpecVersion fails before any other
// check with one message naming the file, its version and the range, and a
// spec holding any units file while declaring less than UnitsFileSpecVersion
// is refused with one message naming project.json. MaxSpecVersion is also
// the current version a migration stamps.
const (
	MinSpecVersion       = 1
	MaxSpecVersion       = 2
	UnitsFileSpecVersion = 2
)

// JournalLineVersion is the journal-line format version a writer stamps
// into the optional per-line "v" field; an absent v means version 1. The
// journal is append-only and permanent, so — unlike the spec_version range —
// there is no upper bound: readers accept every version from 1 forward,
// forever.
const JournalLineVersion = 1

// envelopeFieldNames are the fixed envelope property names no declared
// field may reuse: id, name and description on every type. "content" is
// deliberately not in this set — it is only part of a type's envelope when
// RequiresContent is set (arch_profile_loader.md's "Fixed points": "content
// where the type is content-bearing"), so its collision is checked
// separately, conditioned on that flag, rather than unconditionally here.
// The profile is a description of a vocabulary and cannot reach the
// envelope minimum, so a field colliding with one of these names is
// rejected outright rather than silently shadowing it.
var envelopeFieldNames = map[string]bool{
	"id": true, "name": true, "description": true,
}

// ResolveProfile resolves the profile for the project rooted at specDir: it
// reads "profile.json" beside "project.json" when present, or returns the
// built-in default profile when the file is absent — absence is the
// supported default, never an error. A present file is decoded strictly (no
// unknown top-level fields, so an attempt to declare a fixed point, or a
// document in the retired edges/hashed_fields format, is rejected) and
// validated before it is returned, so a malformed profile fails once,
// early, naming the file and the defect, rather than surfacing downstream
// as a cascade of schema-conformance errors.
func ResolveProfile(specDir string) (*Profile, error) {
	return resolveProfile(os.DirFS(specDir), filepath.Join(specDir, "profile.json"))
}

// ResolveProfileFS is ResolveProfile's in-memory-tree counterpart: it reads
// "profile.json" from fsys rather than a directory on disk, so a caller
// holding a spec as a loaded tree (never written to disk) can resolve its
// profile without materializing anything. The same absence-is-default,
// decode-then-validate sequence applies either way.
func ResolveProfileFS(fsys fs.FS) (*Profile, error) {
	return resolveProfile(fsys, "profile.json")
}

// resolveProfile is ResolveProfile and ResolveProfileFS's shared
// implementation. displayPath is what every error message below names: the
// full disk path ResolveProfile builds from the specDir its caller passed,
// or the bare in-tree name ResolveProfileFS uses since an fs.FS carries no
// disk path of its own to name. Reading itself always goes through fsys at
// the fixed "profile.json" key — only the path an error prints differs.
func resolveProfile(fsys fs.FS, displayPath string) (*Profile, error) {
	data, err := fs.ReadFile(fsys, "profile.json")
	if errors.Is(err, fs.ErrNotExist) {
		return DefaultProfile(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("schema: resolve profile: read %s: %w", displayPath, err)
	}

	p, err := decodeProfile(data)
	if err != nil {
		return nil, fmt.Errorf("schema: resolve profile: parse %s: %w", displayPath, err)
	}
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("schema: resolve profile: %s: %w", displayPath, err)
	}
	p.finalize()
	return p, nil
}

// DefaultProfile returns the built-in default profile: today's ontology,
// resolved from the embedded defaultProfile.json — a document in the
// source tree, identical in format to what a project may commit as
// spec/profile.json, not hand-authored Go values. It is not a privileged
// code path: it is decoded and validated through the exact same
// decodeProfile/Validate steps ResolveProfile runs over a file-backed
// profile, which is what P9 in test_schema_loading.md pins. The embedded
// document is checked at build time (it ships in this package's own tests),
// so a decode or validation failure here is an internal invariant
// violation, not a runtime condition callers should handle — DefaultProfile
// keeps its long-standing no-error signature and panics instead.
func DefaultProfile() *Profile {
	data, err := defaultProfileFS.ReadFile("defaultProfile.json")
	if err != nil {
		panic(fmt.Sprintf("schema: read embedded defaultProfile.json: %v", err))
	}
	p, err := decodeProfile(data)
	if err != nil {
		panic(fmt.Sprintf("schema: decode embedded defaultProfile.json: %v", err))
	}
	if err := p.Validate(); err != nil {
		panic(fmt.Sprintf("schema: embedded defaultProfile.json is invalid: %v", err))
	}
	p.finalize()
	return p
}

// decodeProfile strictly decodes one profile document: no unknown top-level
// or nested fields, so a document in the retired edges/hashed_fields format,
// or one attempting to declare a fixed point, fails here rather than being
// silently accepted with the unrecognized data dropped.
func decodeProfile(data []byte) (*Profile, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var p Profile
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// finalize populates the derived Edges and HashedFields views from
// NodeTypes' declared fields, fills in the default content_prefix and
// leaf_sections conventions a document omitted, and stamps the resolved
// ProfileVersion. Called once resolution succeeds — never on a profile that
// failed Validate — so every consumer that reads these views can assume
// they reflect a valid profile.
func (p *Profile) finalize() {
	p.fillContentConventions()
	if p.version() < unitDeclarationsVersion {
		p.fillUnitDeclarations()
		p.stampResolvedVersion()
	}
	p.fillSimilarityThreshold()
	p.Edges = deriveEdges(p.NodeTypes)
	p.HashedFields = deriveHashedFields(p.NodeTypes)
}

// fillSimilarityThreshold supplies the default profile's similarity
// threshold to a document that declares none — a version 1 or 2 document, or
// a version 3 one omitting the key — so defaultProfile.json stays the single
// place the value is recorded and a resolved profile's threshold is never nil.
func (p *Profile) fillSimilarityThreshold() {
	if p.SimilarityThreshold != nil {
		return
	}
	if def := decodedDefaultProfile(); def.SimilarityThreshold != nil {
		threshold := *def.SimilarityThreshold
		p.SimilarityThreshold = &threshold
	}
}

// version returns the document's effective profile format version: absent
// means version 1.
func (p *Profile) version() int {
	if p.ProfileVersion == nil {
		return 1
	}
	return *p.ProfileVersion
}

// stampResolvedVersion sets the resolved profile's ProfileVersion to the
// current format. Called for a document older than version 3, whose
// resolution fills in the version 3 unit declarations (and, for a version
// 1 document, the version 2 conventions): the resolved document carries
// fields Validate would reject under the older stamp, so leaving
// ProfileVersion at the source's value would hand back a document that
// fails the next time it is resolved. Stamping the current version is what
// makes "the printed document round-trips through this resolution
// unchanged" (arch_profile_loader.md, "Observability") hold for an older
// input too.
func (p *Profile) stampResolvedVersion() {
	version := maxProfileVersion
	p.ProfileVersion = &version
}

// fillUnitDeclarations fills in, for a document older than version 3, the
// declarations version 3 added, from the built-in default profile: the unit
// type at each scope the default declares it (when the document declares no
// type of that name), the ordered mark, step sections and slots on a type
// recognized by (scope, name), the list-of-text fields the default's types
// carry, the units file declaration (only when the unit type was added) and
// the unit type's impact level and absorbable directions. The similarity
// threshold is filled by finalize for every version. A document that already
// declares a value is never overridden; a step section is filled only when
// the type's own leaf carries its heading — a document that declares its
// own leaf_sections without the default's step headings keeps them as
// declared, so no step section is invented for it.
func (p *Profile) fillUnitDeclarations() {
	def := decodedDefaultProfile()

	unitType := ""
	if def.UnitsFile != nil {
		unitType = def.UnitsFile.Type
	}
	docDeclares := map[string]bool{}
	for _, t := range p.NodeTypes {
		docDeclares[t.Name] = true
	}

	unitTypeAdded := false
	for _, d := range def.NodeTypes {
		i := slices.IndexFunc(p.NodeTypes, func(t NodeType) bool { return t.Scope == d.Scope && t.Name == d.Name })
		if i < 0 {
			if d.Name == unitType && !docDeclares[d.Name] {
				p.NodeTypes = append(p.NodeTypes, d)
				unitTypeAdded = true
			}
			continue
		}
		t := &p.NodeTypes[i]
		if d.Ordered && t.RequiresContent {
			t.Ordered = true
			if t.StepSections == nil && d.StepSections != nil && containsAll(t.LeafSections, d.StepSections) {
				t.StepSections = slices.Clone(d.StepSections)
			}
		}
		if t.Slots == nil && !t.RequiresContent {
			t.Slots = slices.Clone(d.Slots)
		}
		for _, f := range d.Fields {
			if f.Kind != FieldKindTextList {
				continue
			}
			if !slices.ContainsFunc(t.Fields, func(have Field) bool { return have.Name == f.Name }) {
				t.Fields = append(t.Fields, f)
			}
		}
	}

	if unitTypeAdded {
		// The units file names the type resolution just added. A document
		// that declares its own type under the default's unit name keeps it
		// as an ordinary array and gets no units file: the composition skips
		// the type a units file names, which would strip that array from the
		// composed schemas and fail the project's existing module.json.
		if p.UnitsFile == nil {
			file := *def.UnitsFile
			p.UnitsFile = &file
		}
		if level, ok := def.ImpactLevels[unitType]; ok {
			if p.ImpactLevels == nil {
				p.ImpactLevels = map[string]string{}
			}
			p.ImpactLevels[unitType] = level
		}
		if dirs, ok := def.Absorbable[unitType]; ok {
			if p.Absorbable == nil {
				p.Absorbable = map[string]AbsorbDirections{}
			}
			p.Absorbable[unitType] = dirs
		}
	}
}

// fillContentConventions fills a content-bearing type's nil ContentPrefix
// and/or nil LeafSections in with the built-in default profile's own
// declaration for a type it recognizes by (Scope, Name) — what
// arch_profile_loader.md's format-version paragraph calls "resolution
// fills in with the default conventions" for a version 1 document, or for
// any document that simply does not restate a built-in type's own
// convention. A type defaultContentConventions does not recognize (a
// wholly custom content-bearing type declaring neither key) is left as the
// document declared it: ContentPrefix stays nil, LeafSections stays nil —
// "empty when the type declares none" is a legal explicit value, not a
// defect.
func (p *Profile) fillContentConventions() {
	conventions := defaultContentConventions()
	for i, t := range p.NodeTypes {
		if !t.RequiresContent {
			continue
		}
		def, ok := conventions[t.Scope+":"+t.Name]
		if !ok {
			continue
		}
		if t.ContentPrefix == nil && def.ContentPrefix != nil {
			p.NodeTypes[i].ContentPrefix = def.ContentPrefix
		}
		if t.LeafSections == nil {
			p.NodeTypes[i].LeafSections = def.LeafSections
		}
	}
}

// decodedDefaultProfile decodes the embedded defaultProfile.json without
// Validate or finalize, a fresh copy on every call. The fill-in lookups read
// it from inside finalize (including DefaultProfile's own), so it must never
// itself resolve a profile.
func decodedDefaultProfile() *Profile {
	data, err := defaultProfileFS.ReadFile("defaultProfile.json")
	if err != nil {
		panic(fmt.Sprintf("schema: read embedded defaultProfile.json: %v", err))
	}
	p, err := decodeProfile(data)
	if err != nil {
		panic(fmt.Sprintf("schema: decode embedded defaultProfile.json: %v", err))
	}
	return p
}

// defaultContentConventions returns the embedded default profile's own
// content-bearing node types, keyed by "<scope>:<name>", decoded directly
// from defaultProfile.json without Validate/finalize — so this lookup never
// itself resolves a profile, which is what lets fillContentConventions call
// it from inside finalize (including DefaultProfile's own) without
// recursing back into DefaultProfile.
func defaultContentConventions() map[string]NodeType {
	p := decodedDefaultProfile()
	out := make(map[string]NodeType, len(p.NodeTypes))
	for _, t := range p.NodeTypes {
		if t.RequiresContent {
			out[t.Scope+":"+t.Name] = t
		}
	}
	return out
}

// deriveEdges rebuilds the earlier profile format's "edges" view from every
// reference-kind field NodeTypes declares, grouped by field name: a field
// name shared by two types (e.g. "uses" declared on both component and
// data_flow) folds into one Edge whose From lists both source types, the
// way one hand-authored edge kind used to — and whose CyclicFrom records
// each declaring type's own Cyclic flag independently, so one type's
// exemption never overrides or is overridden by another's declaration of
// the same-named field. requires_module is not sourced by any declarable
// field — module is never a declarable node type, and requires_module is
// the frame's own fixed edge — so it is appended unconditionally, present
// in every resolved profile's derived view regardless of what NodeTypes
// declares, and always cycle-checked (module is absent from its CyclicFrom).
func deriveEdges(nodeTypes []NodeType) []Edge {
	order := make([]string, 0)
	byKind := map[string]*Edge{}
	for _, t := range nodeTypes {
		for _, f := range t.Fields {
			if f.Kind != FieldKindReference {
				continue
			}
			e, ok := byKind[f.Name]
			if !ok {
				e = &Edge{Kind: f.Name, CyclicFrom: map[string]bool{}}
				byKind[f.Name] = e
				order = append(order, f.Name)
			}
			if !slices.Contains(e.From, t.Name) {
				e.From = append(e.From, t.Name)
			}
			e.CyclicFrom[t.Name] = f.Cyclic
			targets := f.Targets
			if f.AnyType {
				targets = anyTypeTargets(nodeTypes)
			}
			for _, target := range targets {
				if !slices.Contains(e.To, target) {
					e.To = append(e.To, target)
				}
			}
		}
	}

	edges := make([]Edge, 0, len(order)+1)
	for _, kind := range order {
		edges = append(edges, *byKind[kind])
	}
	edges = append(edges, Edge{Kind: "requires_module", From: []string{"module"}, To: []string{"module"}, CyclicFrom: map[string]bool{}})
	return edges
}

// deriveHashedFields rebuilds the earlier profile format's per-(scope,name)
// hashed-field allowlists: the envelope fields that hash today (id, name,
// description) plus every declared field that has not opted out via
// Hashed: false. A content-bearing type gets no entry — its leaf hashes
// from its content file, not its JSON fields, exactly as before.
func deriveHashedFields(nodeTypes []NodeType) map[string][]string {
	out := make(map[string][]string, len(nodeTypes))
	for _, t := range nodeTypes {
		if t.RequiresContent {
			continue
		}
		names := []string{"id", "name", "description"}
		for _, f := range t.Fields {
			if !f.HashParticipates() {
				continue
			}
			names = append(names, f.Name)
		}
		sort.Strings(names)
		out[t.Scope+":"+t.Name] = names
	}
	return out
}

// findField returns the field named fieldName declared on the node type
// named typeName — at the given scope when scope is non-empty, at either
// scope otherwise — the lookup CoverageChain.Edge resolves against, since a
// coverage chain now names a field on its declaring type rather than a
// globally listed edge kind.
func (p *Profile) findField(typeName, scope, fieldName string) (Field, bool) {
	for _, t := range p.NodeTypes {
		if t.Name != typeName {
			continue
		}
		if scope != "" && t.Scope != scope {
			continue
		}
		for _, f := range t.Fields {
			if f.Name == fieldName {
				return f, true
			}
		}
	}
	return Field{}, false
}

// Validate checks the profile document for internal consistency. The
// profile_version check runs first and alone: a version outside the
// supported range fails with one distinct message naming the version and
// the supported range, the migrate-before-using-this-spex signal, before
// any other check runs. Every remaining violation — a node type missing a
// name or plural key or legal scope, a node type named "module" (the
// frame's fixed type, never the profile's to declare — the type-name
// counterpart of the envelope-field collision), a duplicate (scope, name)
// pair, a
// field with an unknown kind, a reference field naming an undeclared target
// type ("module" is never declared, so a reference field naming it always
// fails here), an enumeration on a non-text field, bounds on a non-integer
// field, a duplicate field name within one type, a field name colliding
// with an envelope field, a plan-relevant entry naming an undeclared type
// or a type already listed, a coverage/impact-level/absorbable entry
// naming an undeclared type or a field that does not exist, is not a
// reference field, or does not target the covered type, a content_prefix or
// leaf_sections declared under profile_version 1 or on a type that carries
// no content leaf, or an empty content_prefix —
// is collected and returned together via errors.Join, so a malformed
// profile is reported in one pass rather than one field at a time across
// repeated runs.
//
// Version 3 adds, beyond the above: ordered or slots declared on a type that
// carries no content leaf (ordered) or does carry one (slots), step_sections
// on a type not marked ordered or naming a heading absent from its own
// leaf_sections, a similarity threshold outside 0 to 1, a units file naming
// an undeclared type or a non-bare file, any_type on a non-reference field
// or beside targets, and any version 3 key (the text_list kind included)
// under an earlier profile_version, the fix being to stamp version 3.
func (p *Profile) Validate() error {
	if p.ProfileVersion != nil && (*p.ProfileVersion < minProfileVersion || *p.ProfileVersion > maxProfileVersion) {
		return fmt.Errorf("profile_version: %d: unsupported (supported: %d-%d)", *p.ProfileVersion, minProfileVersion, maxProfileVersion)
	}

	var errs []error
	check := func(cond bool, path, msg string) {
		if !cond {
			errs = append(errs, fmt.Errorf("%s: %s", path, msg))
		}
	}

	declared := map[string]bool{}
	seenScoped := map[string]bool{}
	for i, t := range p.NodeTypes {
		path := fmt.Sprintf("node_types[%d]", i)
		check(t.Name != "", path, "name: required")
		check(t.Name != "module", path, `name: "module" is the frame's fixed type and cannot be declared`)
		check(t.PluralKey != "", path, "plural_key: required")
		check(t.Scope == "project" || t.Scope == "module", path, `scope: must be "project" or "module"`)
		if t.Name != "" && (t.Scope == "project" || t.Scope == "module") {
			key := t.Scope + ":" + t.Name
			check(!seenScoped[key], path, fmt.Sprintf("duplicate node type %q declared for scope %q", t.Name, t.Scope))
			seenScoped[key] = true
		}
		if t.Name != "" {
			declared[t.Name] = true
		}
	}

	effectiveVersion := 1
	if p.ProfileVersion != nil {
		effectiveVersion = *p.ProfileVersion
	}
	for i, t := range p.NodeTypes {
		path := fmt.Sprintf("node_types[%d]", i)
		if t.ContentPrefix == nil && t.LeafSections == nil {
			continue
		}
		check(effectiveVersion >= 2, path, "content_prefix/leaf_sections: require profile_version 2 (declared under profile_version 1); the fix is to stamp profile_version 2")
		check(t.RequiresContent, path, fmt.Sprintf("content_prefix/leaf_sections: declared on node type %q, which carries no content leaf", t.Name))
		if t.ContentPrefix != nil {
			check(*t.ContentPrefix != "", path, "content_prefix: must not be empty")
		}
	}

	versionFix := func(key string) string {
		return fmt.Sprintf("%s: requires profile_version %d (declared under profile_version %d); the fix is to stamp profile_version %d", key, unitDeclarationsVersion, effectiveVersion, unitDeclarationsVersion)
	}
	for i, t := range p.NodeTypes {
		path := fmt.Sprintf("node_types[%d]", i)
		if t.Ordered {
			check(effectiveVersion >= unitDeclarationsVersion, path, versionFix("ordered"))
			check(t.RequiresContent, path, fmt.Sprintf("ordered: declared on node type %q, which carries no content leaf", t.Name))
		}
		if t.StepSections != nil {
			check(effectiveVersion >= unitDeclarationsVersion, path, versionFix("step_sections"))
			check(t.Ordered, path, fmt.Sprintf("step_sections: declared on node type %q, which is not marked ordered", t.Name))
			leaf := t.LeafSections
			if leaf == nil {
				if def, ok := defaultContentConventions()[t.Scope+":"+t.Name]; ok {
					leaf = def.LeafSections
				}
			}
			seen := map[string]bool{}
			for _, step := range t.StepSections {
				check(slices.Contains(leaf, step), path, fmt.Sprintf("step_sections: heading %q is absent from the type's own leaf_sections", step))
				check(!seen[step], path, fmt.Sprintf("step_sections: heading %q listed twice", step))
				seen[step] = true
			}
		}
		if t.Slots != nil {
			check(effectiveVersion >= unitDeclarationsVersion, path, versionFix("slots"))
			check(!t.RequiresContent, path, fmt.Sprintf("slots: declared on node type %q, which carries a content leaf", t.Name))
			seen := map[string]bool{}
			for _, slot := range t.Slots {
				check(slot != "", path, "slots: slot name must not be empty")
				check(!seen[slot], path, fmt.Sprintf("slots: slot %q listed twice", slot))
				seen[slot] = true
			}
		}
	}
	if p.UnitsFile != nil {
		check(effectiveVersion >= unitDeclarationsVersion, "units_file", versionFix("units_file"))
		check(declared[p.UnitsFile.Type], "units_file", fmt.Sprintf("type: undeclared node type %q", p.UnitsFile.Type))
		check(p.UnitsFile.File != "", "units_file", "file: required")
		// Not among the malformed conditions arch_profile_loader.md enumerates:
		// kept as a guard so the units file always sits beside module.json, and
		// carried in drifts/drift-spexmachina-ooeu.7.json for the spec to adopt.
		check(p.UnitsFile.File == filepath.Base(p.UnitsFile.File) && p.UnitsFile.File != "." && p.UnitsFile.File != "..", "units_file", fmt.Sprintf("file: %q must be a bare file name", p.UnitsFile.File))
	}
	if p.SimilarityThreshold != nil {
		check(effectiveVersion >= unitDeclarationsVersion, "similarity_threshold", versionFix("similarity_threshold"))
		check(*p.SimilarityThreshold >= 0 && *p.SimilarityThreshold <= 1, "similarity_threshold", fmt.Sprintf("%v: must be between 0 and 1", *p.SimilarityThreshold))
	}

	for i, t := range p.NodeTypes {
		typePath := fmt.Sprintf("node_types[%d]", i)
		seenFields := map[string]bool{}
		for j, f := range t.Fields {
			path := fmt.Sprintf("%s.fields[%d]", typePath, j)

			if envelopeFieldNames[f.Name] || (f.Name == "content" && t.RequiresContent) {
				errs = append(errs, fmt.Errorf("%s: field %q: collides with the envelope", path, f.Name))
			}
			if seenFields[f.Name] {
				errs = append(errs, fmt.Errorf("%s: field %q: duplicate field name on node type %q", path, f.Name, t.Name))
			}
			seenFields[f.Name] = true

			switch f.Kind {
			case FieldKindText, FieldKindInteger, FieldKindReference, FieldKindTextList:
			default:
				errs = append(errs, fmt.Errorf("%s: field %q: unknown kind %q", path, f.Name, f.Kind))
				continue
			}

			if len(f.Enum) > 0 && f.Kind != FieldKindText {
				errs = append(errs, fmt.Errorf("%s: field %q: enum is only valid on a text field", path, f.Name))
			}
			if (f.Minimum != nil || f.Maximum != nil) && f.Kind != FieldKindInteger {
				errs = append(errs, fmt.Errorf("%s: field %q: minimum/maximum are only valid on an integer field", path, f.Name))
			}

			if f.Kind == FieldKindTextList {
				check(effectiveVersion >= unitDeclarationsVersion, path, fmt.Sprintf("field %q: %s", f.Name, versionFix("kind text_list")))
			}
			if f.AnyType {
				check(effectiveVersion >= unitDeclarationsVersion, path, fmt.Sprintf("field %q: %s", f.Name, versionFix("any_type")))
				check(f.Kind == FieldKindReference, path, fmt.Sprintf("field %q: any_type is only valid on a reference field", f.Name))
				check(len(f.Targets) == 0, path, fmt.Sprintf("field %q: any_type excludes targets", f.Name))
			}
			if f.Kind == FieldKindReference {
				check(f.AnyType || len(f.Targets) > 0, path, fmt.Sprintf("field %q: targets: at least one node type required", f.Name))
				for _, target := range f.Targets {
					check(declared[target], path, fmt.Sprintf("field %q: targets: undeclared node type %q", f.Name, target))
				}
			} else if len(f.Targets) > 0 {
				errs = append(errs, fmt.Errorf("%s: field %q: targets is only valid on a reference field", path, f.Name))
			}
		}
	}

	for i, c := range p.CoverageChains {
		path := fmt.Sprintf("coverage_chains[%d]", i)
		check(declared[c.CoveredType], path, fmt.Sprintf("covered_type: undeclared node type %q", c.CoveredType))
		check(declared[c.CoveringType], path, fmt.Sprintf("covering_type: undeclared node type %q", c.CoveringType))
		if declared[c.CoveringType] {
			f, ok := p.findField(c.CoveringType, c.CoveringScope, c.Edge)
			if !ok {
				errs = append(errs, fmt.Errorf("%s: edge: covering type %q declares no field named %q", path, c.CoveringType, c.Edge))
			} else {
				check(f.Kind == FieldKindReference, path, fmt.Sprintf("edge: field %q on %q is not a reference field", c.Edge, c.CoveringType))
				check(slices.Contains(f.Targets, c.CoveredType), path, fmt.Sprintf("edge: field %q on %q does not target %q", c.Edge, c.CoveringType, c.CoveredType))
			}
		}
	}

	seenPlanRelevant := map[string]bool{}
	for i, name := range p.PlanRelevant {
		path := fmt.Sprintf("plan_relevant[%d]", i)
		check(declared[name], path, fmt.Sprintf("undeclared node type %q", name))
		check(!seenPlanRelevant[name], path, fmt.Sprintf("node type %q already listed", name))
		seenPlanRelevant[name] = true
	}
	for name := range p.ImpactLevels {
		check(declared[name], "impact_levels", fmt.Sprintf("undeclared node type %q", name))
	}
	for name := range p.Absorbable {
		check(declared[name], "absorbable", fmt.Sprintf("undeclared node type %q", name))
	}

	return errors.Join(errs...)
}

// ProjectNodeTypes returns the profile's project-scoped node types,
// converted to the ProjectNodeType shape ComposeProjectSchema consumes. The
// type the units file declaration names is skipped: units live in their own
// file, never as an array of project.json.
func (p *Profile) ProjectNodeTypes() []ProjectNodeType {
	var out []ProjectNodeType
	for _, t := range p.NodeTypes {
		if t.Scope != "project" || p.IsUnitType(t.Name) {
			continue
		}
		out = append(out, ProjectNodeType{
			Name:            t.Name,
			PluralKey:       t.PluralKey,
			RequiresContent: t.RequiresContent,
			Fields:          t.Fields,
			Comment:         t.Comment,
		})
	}
	return out
}

// ModuleNodeTypes returns the profile's module-scoped node types, converted
// to the ModuleNodeType shape ComposeModuleSchema consumes. The type the
// units file declaration names is skipped: units live in their own file,
// never as an array of module.json.
func (p *Profile) ModuleNodeTypes() []ModuleNodeType {
	var out []ModuleNodeType
	for _, t := range p.NodeTypes {
		if t.Scope != "module" || p.IsUnitType(t.Name) {
			continue
		}
		out = append(out, ModuleNodeType{
			Name:            t.Name,
			PluralKey:       t.PluralKey,
			RequiresContent: t.RequiresContent,
			Fields:          t.Fields,
			Comment:         t.Comment,
		})
	}
	return out
}

// anyTypeTargets returns what an any-type reference field may point at: every
// declared node type at either scope, in declaration order, together with
// the project and module identities, which are not declarable types but are
// legal targets of exactly this kind of reference.
func anyTypeTargets(nodeTypes []NodeType) []string {
	var out []string
	for _, t := range nodeTypes {
		if !slices.Contains(out, t.Name) {
			out = append(out, t.Name)
		}
	}
	for _, identity := range []string{"project", "module"} {
		if !slices.Contains(out, identity) {
			out = append(out, identity)
		}
	}
	return out
}

// containsAll reports whether every element of want is in have.
func containsAll(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}
