package render

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// setupMultiModuleSpec creates a two-module fixture matching the test spec.
func setupMultiModuleSpec(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	proj := `{
		"name": "test-project",
		"description": "A test spec",
		"requirements": [
			{"id": "112233445566", "type": "functional", "name": "Parse input", "description": "Accept structured input and parse it."},
			{"id": "665544332211", "type": "functional", "name": "Build output", "description": "Build output from parsed input."},
			{"id": "778899aabbcc", "type": "non_functional", "name": "Performance", "description": "Complete within 2 seconds."}
		],
		"modules": [
			{"id": "111111111111", "name": "alpha", "path": "alpha", "description": "Alpha module"},
			{"id": "222222222222", "name": "beta", "path": "beta", "description": "Beta module", "requires_module": ["111111111111"]}
		]
	}`
	writeFile(t, dir, "project.json", proj)

	// Alpha module
	alphaDir := filepath.Join(dir, "alpha")
	os.MkdirAll(alphaDir, 0755)
	alphaMod := `{
		"name": "alpha",
		"description": "Alpha module description",
		"requirements": [
			{"id": "aabbccddeeff", "type": "functional", "title": "Parse", "preq_id": "aabbccddeeff", "depends_on": []},
			{"id": "ffeeddccbbaa", "type": "functional", "title": "Build", "preq_id": "ffeeddccbbaa"}
		],
		"components": [
			{"id": "aabbccddeeff", "name": "Parser", "description": "Parses input into AST.", "content": "arch_parser.md", "implements": ["aabbccddeeff"], "uses": []},
			{"id": "ffeeddccbbaa", "name": "Builder", "description": "Builds output from AST.", "content": "arch_builder.md", "implements": ["ffeeddccbbaa"], "uses": ["aabbccddeeff"]}
		],
		"test_sections": [
			{"id": "aabbccddeeff", "name": "Parsing tests", "content": "test_parsing.md", "describes": ["aabbccddeeff"]}
		],
		"data_flows": [
			{"id": "aabbccddeeff", "name": "Build Pipeline", "description": "Parse then build.", "content": "flow_build_pipeline.md", "uses": ["aabbccddeeff", "ffeeddccbbaa"]}
		]
	}`
	writeFile(t, alphaDir, "module.json", alphaMod)
	writeFile(t, alphaDir, "arch_parser.md", "# Parser\n\nParses input into AST.\n")
	writeFile(t, alphaDir, "arch_builder.md", "# Builder\n\nBuilds output from AST.\n\n## Algorithm\n\nWalk the tree depth-first.\n")
	writeFile(t, alphaDir, "test_parsing.md", "# Parsing tests\n\nCover recursive descent.\n")
	writeFile(t, alphaDir, "flow_build_pipeline.md", "# Build Pipeline\n\nParse then build.\n")

	// Beta module
	betaDir := filepath.Join(dir, "beta")
	os.MkdirAll(betaDir, 0755)
	betaMod := `{
		"name": "beta",
		"description": "Beta module description",
		"requirements": [
			{"id": "aabbccddeeff", "type": "functional", "title": "Consume", "preq_id": "aabbccddeeff"}
		],
		"components": [
			{"id": "aabbccddeeff", "name": "Consumer", "description": "Consumes built output.", "content": "arch_consumer.md", "implements": ["aabbccddeeff"]}
		],
		"test_sections": [
			{"id": "aabbccddeeff", "name": "Consumption tests", "content": "test_consumption.md", "describes": ["aabbccddeeff"]}
		]
	}`
	writeFile(t, betaDir, "module.json", betaMod)
	writeFile(t, betaDir, "arch_consumer.md", "# Consumer\n\nConsumes built output.\n")
	writeFile(t, betaDir, "test_consumption.md", "# Consumption tests\n\nCover the output.\n")

	return dir
}

// S1: Parse minimal valid spec into SpecGraph
func TestFR1_S1_ParseMinimalSpec(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "minimal",
		"modules": [{"id": "mod1mod1mod1", "name": "mod1", "path": "mod1"}]
	}`)
	modDir := filepath.Join(dir, "mod1")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "mod1",
		"components": [{"id": "aabbccddeeff", "name": "Comp1", "content": "arch_comp1.md"}]
	}`)
	writeFile(t, modDir, "arch_comp1.md", "# Comp1\n")

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if graph.Project.Name != "minimal" {
		t.Fatalf("want project name 'minimal', got %q", graph.Project.Name)
	}
	if len(graph.Modules) != 1 {
		t.Fatalf("want 1 module, got %d", len(graph.Modules))
	}
	if graph.Modules[0].Spec.Name != "mod1" {
		t.Fatalf("want module name 'mod1', got %q", graph.Modules[0].Spec.Name)
	}
}

// S2: Content map populated with all markdown leaves
func TestFR1_S2_ContentMapPopulated(t *testing.T) {
	dir := setupMultiModuleSpec(t)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	alpha := graph.Modules[0]
	if len(alpha.Content) != 4 {
		t.Fatalf("want 4 content entries for alpha, got %d", len(alpha.Content))
	}

	for _, key := range []string{"arch_parser.md", "arch_builder.md", "test_parsing.md", "flow_build_pipeline.md"} {
		if _, ok := alpha.Content[key]; !ok {
			t.Fatalf("missing content key %q", key)
		}
	}

	// Verify content is byte-identical to source
	parserContent, _ := os.ReadFile(filepath.Join(dir, "alpha", "arch_parser.md"))
	if alpha.Content["arch_parser.md"] != string(parserContent) {
		t.Fatal("content not byte-identical to source file")
	}
}

// S3: Multi-module spec with cross-module dependency
func TestFR1_S3_MultiModule(t *testing.T) {
	dir := setupMultiModuleSpec(t)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(graph.Modules) != 2 {
		t.Fatalf("want 2 modules, got %d", len(graph.Modules))
	}

	// Module ordering matches declaration order
	if graph.Modules[0].Module.Name != "alpha" {
		t.Fatalf("want first module 'alpha', got %q", graph.Modules[0].Module.Name)
	}
	if graph.Modules[1].Module.Name != "beta" {
		t.Fatalf("want second module 'beta', got %q", graph.Modules[1].Module.Name)
	}

	// Beta requires_module preserved
	if len(graph.Modules[1].Module.RequiresModule) != 1 || graph.Modules[1].Module.RequiresModule[0] != "111111111111" {
		t.Fatalf("beta should require alpha, got %v", graph.Modules[1].Module.RequiresModule)
	}
}

// S4: Project-level requirements preserved
func TestFR1_S4_ProjectRequirements(t *testing.T) {
	dir := setupMultiModuleSpec(t)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(graph.Project.Requirements) != 3 {
		t.Fatalf("want 3 project requirements, got %d", len(graph.Project.Requirements))
	}

	wantReqs := []schema.Requirement{
		{ID: "112233445566", Type: "functional", Title: "Parse input", Description: "Accept structured input and parse it."},
		{ID: "665544332211", Type: "functional", Title: "Build output", Description: "Build output from parsed input."},
		{ID: "778899aabbcc", Type: "non_functional", Title: "Performance", Description: "Complete within 2 seconds."},
	}
	for i, want := range wantReqs {
		got := graph.Project.Requirements[i]
		if got.ID != want.ID || got.Type != want.Type || got.Title != want.Title || got.Description != want.Description {
			t.Fatalf("requirement %d: want %+v, got %+v", i, want, got)
		}
	}
}

// S5: All module-level edge types preserved
func TestFR1_S5_EdgeTypesPreserved(t *testing.T) {
	dir := setupMultiModuleSpec(t)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	alpha := graph.Modules[0].Spec
	// Component implements
	if len(alpha.Components[0].Implements) != 1 || alpha.Components[0].Implements[0] != "aabbccddeeff" {
		t.Fatalf("Parser should implement [aabbccddeeff], got %v", alpha.Components[0].Implements)
	}
	// Component uses
	if len(alpha.Components[1].Uses) != 1 || alpha.Components[1].Uses[0] != "aabbccddeeff" {
		t.Fatalf("Builder should use [aabbccddeeff], got %v", alpha.Components[1].Uses)
	}
	// Impl describes
	if len(alpha.TestSections[0].Describes) != 1 || alpha.TestSections[0].Describes[0] != "aabbccddeeff" {
		t.Fatalf("TestSection should describe [aabbccddeeff], got %v", alpha.TestSections[0].Describes)
	}
	// DataFlow uses
	if len(alpha.DataFlows[0].Uses) != 2 {
		t.Fatalf("DataFlow should use 2 components, got %v", alpha.DataFlows[0].Uses)
	}
	// Requirement preq_id
	if alpha.Requirements[0].PreqID != "aabbccddeeff" {
		t.Fatalf("alpha req 1 should have preq_id aabbccddeeff, got %s", alpha.Requirements[0].PreqID)
	}
}

// S6: Content with special characters and unicode
func TestFR1_S6_UnicodeContent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "unicode-test",
		"modules": [{"id": "u00000000001", "name": "u", "path": "u"}]
	}`)
	modDir := filepath.Join(dir, "u")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "u",
		"components": [{"id": "aabbccddeeff", "name": "Comp", "content": "arch_comp.md"}]
	}`)

	unicodeContent := "# Comp\n\nUnicode: 日本語 🎉\n\n```go\nfunc main() { fmt.Println(\"hello\") }\n```\n\n" + strings.Repeat("x", 1100) + "\n"
	writeFile(t, modDir, "arch_comp.md", unicodeContent)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if graph.Modules[0].Content["arch_comp.md"] != unicodeContent {
		t.Fatal("unicode content not preserved verbatim")
	}
}

// E1: Missing project.json
func TestFR1_E1_MissingProjectJSON(t *testing.T) {
	dir := t.TempDir()
	_, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for missing project.json")
	}
	if !strings.Contains(err.Error(), "project.json") {
		t.Fatalf("error should mention project.json, got: %v", err)
	}
}

// E2: Missing module.json for declared module
func TestFR1_E2_MissingModuleJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [{"id": "gamma0000001", "name": "gamma", "path": "gamma"}]
	}`)
	os.MkdirAll(filepath.Join(dir, "gamma"), 0755)

	_, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for missing module.json")
	}
	if !strings.Contains(err.Error(), "gamma") {
		t.Fatalf("error should mention module name 'gamma', got: %v", err)
	}
}

// E3: Missing content leaf file
func TestFR1_E3_MissingContentFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}]
	}`)
	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "m",
		"components": [{"id": "aabbccddeeff", "name": "C", "content": "arch_missing.md"}]
	}`)

	_, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for missing content file")
	}
	if !strings.Contains(err.Error(), "arch_missing.md") {
		t.Fatalf("error should mention missing file, got: %v", err)
	}
}

// E4: Malformed JSON in project.json
func TestFR1_E4_MalformedProjectJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{"name": "test",}`)

	_, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for malformed project.json")
	}
	if !strings.Contains(err.Error(), "project.json") {
		t.Fatalf("error should mention project.json, got: %v", err)
	}
}

// E5: Malformed JSON in module.json
func TestFR1_E5_MalformedModuleJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [
			{"id": "aa0000000001", "name": "alpha", "path": "alpha"},
			{"id": "bb0000000001", "name": "gremlin", "path": "gremlin"}
		]
	}`)
	alphaDir := filepath.Join(dir, "alpha")
	os.MkdirAll(alphaDir, 0755)
	writeFile(t, alphaDir, "module.json", `{"name": "alpha"}`)

	gremlinDir := filepath.Join(dir, "gremlin")
	os.MkdirAll(gremlinDir, 0755)
	writeFile(t, gremlinDir, "module.json", `{bad json`)

	graph, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for malformed module.json")
	}
	if !strings.Contains(err.Error(), "gremlin") {
		t.Fatalf("error should identify the failing module 'gremlin', got: %v", err)
	}
	if strings.Contains(err.Error(), "alpha") {
		t.Fatalf("error should not implicate the well-formed module 'alpha', got: %v", err)
	}
	if graph != nil {
		t.Fatal("want nil graph when a module fails to parse, not partial results")
	}
}

// E6: Empty content file
func TestFR1_E6_EmptyContentFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}]
	}`)
	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "m",
		"components": [{"id": "aabbccddeeff", "name": "C", "content": "arch_c.md"}]
	}`)
	writeFile(t, modDir, "arch_c.md", "")

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if graph.Modules[0].Content["arch_c.md"] != "" {
		t.Fatal("empty content file should produce empty string")
	}
}

// E7: Spec directory does not exist
func TestFR1_E7_NonExistentDir(t *testing.T) {
	_, err := ReadSpec("/tmp/nonexistent-spec-dir-xyz")
	if err == nil {
		t.Fatal("want error for non-existent directory")
	}
}

// S7: Sections array parsed into SpecGraph
func TestFR1_S7_SectionsParsed(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "sections-test",
		"modules": [{"id": "delivery0001", "name": "delivery", "path": "delivery"}],
		"sections": [
			{
				"id": "section00001",
				"name": "delivery",
				"type": "coupled",
				"versioning": {"scheme": "semver", "source": "git-tag"},
				"artifacts": [{"id": 1, "name": "app", "type": "binary"}]
			}
		]
	}`)
	modDir := filepath.Join(dir, "delivery")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{"name": "delivery"}`)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Project.Sections) != 1 {
		t.Fatalf("want 1 section, got %d", len(graph.Project.Sections))
	}

	sec := graph.Project.Sections[0]
	if sec.ID != "section00001" {
		t.Fatalf("want section ID section00001, got %s", sec.ID)
	}
	if sec.Name != "delivery" {
		t.Fatalf("want section name 'delivery', got %q", sec.Name)
	}
	if sec.Type != "coupled" {
		t.Fatalf("want section type 'coupled', got %q", sec.Type)
	}

	// Raw content preserved for renderer access without knowing schema
	if len(sec.Raw) == 0 {
		t.Fatal("section Raw should be populated")
	}
	var freeform map[string]any
	if err := json.Unmarshal(sec.Raw, &freeform); err != nil {
		t.Fatalf("section Raw not valid JSON: %v", err)
	}
	if _, ok := freeform["versioning"]; !ok {
		t.Fatal("section Raw should contain 'versioning' freeform field")
	}
	if _, ok := freeform["artifacts"]; !ok {
		t.Fatal("section Raw should contain 'artifacts' freeform field")
	}
}

// S8: Sections absent from project.json
func TestFR1_S8_SectionsAbsent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "no-sections",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}]
	}`)
	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{"name": "m"}`)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Project.Sections) != 0 {
		t.Fatalf("want no sections, got %d", len(graph.Project.Sections))
	}
}

// S9: a profile declaring a new content-bearing, module-scoped type
// ("endpoint") with its own edge kind must reach the generic Nodes list —
// name, content, module and edge target — and have its content leaf read
// into the module's Content map, exactly as a built-in type does, for
// every entry the module declares (test_spec_reading.md S9 uses two
// endpoints precisely so "both endpoint nodes" is a real assertion, not
// a single-entry loop that would pass even if only the first entry were
// read). Mirrors merkle's TestS11_BuildTree_ProfileDeclaredContentTypeGetsALeaf.
func TestFR1_S9_ProfileDeclaredTypeFlowsGenerically(t *testing.T) {
	dir := t.TempDir()

	profile := schema.DefaultProfile()
	profile.NodeTypes = append(profile.NodeTypes, schema.NodeType{
		Name:            "endpoint",
		PluralKey:       "endpoints",
		Scope:           "module",
		RequiresContent: true,
		Fields: []schema.Field{
			{Name: "calls", Kind: schema.FieldKindReference, Targets: []string{"component"}},
		},
	})
	profileJSON, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	writeFile(t, dir, "profile.json", string(profileJSON))

	writeFile(t, dir, "project.json", `{
		"name": "endpoint-project",
		"modules": [{"id": "api0000api00", "name": "api", "path": "api"}]
	}`)

	modDir := filepath.Join(dir, "api")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "api",
		"components": [{"id": "aabbccddeeff", "name": "Widgets", "content": "arch_widgets.md"}],
		"endpoints": [
			{"id": "112233445566", "name": "GET /v1/widgets", "content": "endpoint_get_widgets.md", "calls": ["aabbccddeeff"]},
			{"id": "665544332211", "name": "POST /v1/widgets", "content": "endpoint_post_widgets.md", "calls": ["aabbccddeeff"]}
		]
	}`)
	writeFile(t, modDir, "arch_widgets.md", "# Widgets\n")
	writeFile(t, modDir, "endpoint_get_widgets.md", "# GET /v1/widgets\n")
	writeFile(t, modDir, "endpoint_post_widgets.md", "# POST /v1/widgets\n")

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if graph.Profile == nil {
		t.Fatal("want resolved Profile on SpecGraph")
	}

	endpoints := make(map[string]*Node)
	for i := range graph.Modules[0].Nodes {
		if graph.Modules[0].Nodes[i].Type == "endpoint" {
			endpoints[graph.Modules[0].Nodes[i].ID] = &graph.Modules[0].Nodes[i]
		}
	}
	if len(endpoints) != 2 {
		t.Fatalf("want both endpoint Nodes in the module's generic Nodes list, got %d", len(endpoints))
	}

	get := endpoints["112233445566"]
	if get == nil {
		t.Fatal("want the GET endpoint Node")
	}
	if get.Name != "GET /v1/widgets" {
		t.Fatalf("GET endpoint name: want 'GET /v1/widgets', got %q", get.Name)
	}
	if get.Module != "api" {
		t.Fatalf("GET endpoint module: want 'api', got %q", get.Module)
	}
	if get.Content != "endpoint_get_widgets.md" {
		t.Fatalf("GET endpoint content ref: want 'endpoint_get_widgets.md', got %q", get.Content)
	}
	if got := get.Edges["calls"]; len(got) != 1 || got[0] != "aabbccddeeff" {
		t.Fatalf("GET endpoint calls edge: want [aabbccddeeff], got %v", got)
	}
	if content, ok := graph.Modules[0].Content["endpoint_get_widgets.md"]; !ok || content != "# GET /v1/widgets\n" {
		t.Fatalf("GET endpoint content leaf not read into module Content map, got %q (ok=%v)", content, ok)
	}

	post := endpoints["665544332211"]
	if post == nil {
		t.Fatal("want the POST endpoint Node")
	}
	if post.Name != "POST /v1/widgets" {
		t.Fatalf("POST endpoint name: want 'POST /v1/widgets', got %q", post.Name)
	}
	if post.Content != "endpoint_post_widgets.md" {
		t.Fatalf("POST endpoint content ref: want 'endpoint_post_widgets.md', got %q", post.Content)
	}
	if content, ok := graph.Modules[0].Content["endpoint_post_widgets.md"]; !ok || content != "# POST /v1/widgets\n" {
		t.Fatalf("POST endpoint content leaf not read into module Content map, got %q (ok=%v)", content, ok)
	}
}

// Not a numbered test_spec_reading.md scenario: S9 covers a profile-declared
// type beyond the built-in five; this checks the other direction it implies
// but does not itself spell out — that the built-in five keep flowing
// through the generic Nodes/ProjectNodes lists too, not only through the
// fixed Project/ModuleSpec fields, so a renderer walking Nodes sees the same
// declarations a renderer walking the fixed fields sees.
func TestFR1_BuiltinTypesFlowGenerically(t *testing.T) {
	dir := setupMultiModuleSpec(t)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(graph.ProjectNodes) != 3 {
		t.Fatalf("want 3 generic project nodes (requirements), got %d", len(graph.ProjectNodes))
	}
	for _, n := range graph.ProjectNodes {
		if n.Type != "requirement" {
			t.Fatalf("want project node type 'requirement', got %q", n.Type)
		}
	}
	if graph.ProjectNodes[0].Name != "Parse input" {
		t.Fatalf("project requirement name falls back to title: want 'Parse input', got %q", graph.ProjectNodes[0].Name)
	}

	alpha := graph.Modules[0]
	var componentTypeCount, dataFlowTypeCount, testSectionTypeCount int
	var parser *Node
	for i := range alpha.Nodes {
		switch alpha.Nodes[i].Type {
		case "component":
			componentTypeCount++
			if alpha.Nodes[i].Name == "Parser" {
				parser = &alpha.Nodes[i]
			}
		case "data_flow":
			dataFlowTypeCount++
		case "test_section":
			testSectionTypeCount++
		}
	}
	if componentTypeCount != 2 {
		t.Fatalf("want 2 generic component nodes, got %d", componentTypeCount)
	}
	if dataFlowTypeCount != 1 {
		t.Fatalf("want 1 generic data_flow node, got %d", dataFlowTypeCount)
	}
	if testSectionTypeCount != 1 {
		t.Fatalf("want 1 generic test_section node, got %d", testSectionTypeCount)
	}
	if parser == nil {
		t.Fatal("want a generic node named 'Parser'")
	}
	if got := parser.Edges["implements"]; len(got) != 1 || got[0] != "aabbccddeeff" {
		t.Fatalf("Parser implements edge: want [aabbccddeeff], got %v", got)
	}
}

// Not a numbered test_spec_reading.md scenario: no edge case there covers
// profile.json itself (it predates the profile), but the same contract
// those do applies — a malformed profile.json is one failure off ReadSpec,
// named as the spec directory's own parse failure rather than a downstream
// lookup failure once a renderer starts walking the (never-produced) graph.
func TestFR1_MalformedProfileJSON(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "profile.json", "{not valid json")
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}]
	}`)
	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{"name": "m"}`)

	_, err := ReadSpec(dir)
	if err == nil {
		t.Fatal("want error for malformed profile.json")
	}
	if !strings.Contains(err.Error(), "profile.json") {
		t.Fatalf("error should mention profile.json, got: %v", err)
	}
}

// Not a numbered test_spec_reading.md scenario: a profile-declared,
// project-scoped, content-bearing type (ComposeProjectSchema allows one when
// RequiresContent is set) must have its content leaf read too, exactly as a
// module-scoped one does — the failure flow_render_pipeline.md names is
// content invisible to all three formats at once with no missing-file error,
// which a Node with a populated Content path but no read behind it produces
// silently.
func TestFR1_ProjectScopedContentTypeIsRead(t *testing.T) {
	dir := t.TempDir()

	profile := schema.DefaultProfile()
	profile.NodeTypes = append(profile.NodeTypes, schema.NodeType{
		Name:            "policy",
		PluralKey:       "policies",
		Scope:           "project",
		RequiresContent: true,
	})
	profileJSON, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	writeFile(t, dir, "profile.json", string(profileJSON))

	writeFile(t, dir, "project.json", `{
		"name": "policy-project",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}],
		"policies": [
			{"id": "aabbccddeeff", "name": "Retention", "content": "policy_retention.md"}
		]
	}`)
	writeFile(t, dir, "policy_retention.md", "# Retention\n")

	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{"name": "m"}`)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var policy *Node
	for i := range graph.ProjectNodes {
		if graph.ProjectNodes[i].Type == "policy" {
			policy = &graph.ProjectNodes[i]
		}
	}
	if policy == nil {
		t.Fatal("want a Node of type 'policy' in ProjectNodes")
	}
	if policy.Content != "policy_retention.md" {
		t.Fatalf("policy content ref: want 'policy_retention.md', got %q", policy.Content)
	}
	if content, ok := graph.Content["policy_retention.md"]; !ok || content != "# Retention\n" {
		t.Fatalf("policy content leaf not read into SpecGraph.Content, got %q (ok=%v)", content, ok)
	}
}

// E8: Module with no content fields
func TestFR1_E8_ModuleWithNoContent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "test",
		"modules": [{"id": "m00000000001", "name": "m", "path": "m"}]
	}`)
	modDir := filepath.Join(dir, "m")
	os.MkdirAll(modDir, 0755)
	writeFile(t, modDir, "module.json", `{
		"name": "m",
		"components": [{"id": "aabbccddeeff", "name": "C"}],
		"test_sections": [{"id": "aabbccddeeff", "name": "I"}]
	}`)

	graph, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(graph.Modules[0].Content) != 0 {
		t.Fatalf("want empty content map, got %d entries", len(graph.Modules[0].Content))
	}
}

// setupUnitsSpec builds the S10 fixture: a spec_version 2 spec whose module
// carries a claims.json (a statement owned by a requirement, a term owned by
// the module, a statement owned by a component) and whose project carries a
// claims.json with one exit code.
func setupUnitsSpec(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "p", "description": "d", "spec_version": 2,
		"requirements": [{"id": "112233445566", "type": "functional", "name": "R", "description": "r"}],
		"modules": [{"id": "111111111111", "name": "alpha", "path": "alpha", "description": "Alpha"}]
	}`)
	writeFile(t, dir, "claims.json", `{"units": [
		{"id": "c00000000001", "name": "aaaaaaaaaaa1", "owner": "72c63b50a370", "kind": "exit_code", "label": "ok", "value": 0, "text": "success"}
	]}`)
	alpha := filepath.Join(dir, "alpha")
	if err := os.MkdirAll(alpha, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, alpha, "module.json", `{
		"name": "alpha", "description": "Alpha module",
		"requirements": [{"id": "aabbccddeeff", "type": "functional", "name": "Req", "preq_id": "112233445566"}],
		"components": [{"id": "ccccccccccc1", "name": "Comp", "description": "c", "content": "arch_comp.md", "implements": ["aabbccddeeff"]}]
	}`)
	writeFile(t, alpha, "arch_comp.md", "# Comp\n\n## Responsibilities\n\n- [[c00000000003|u]]\n")
	writeFile(t, alpha, "claims.json", `{"units": [
		{"id": "c00000000002", "name": "aaaaaaaaaaa2", "owner": "aabbccddeeff", "text": "The requirement statement."},
		{"id": "c00000000003", "name": "aaaaaaaaaaa3", "owner": "ccccccccccc1", "kind": "statement", "text": "The component statement."},
		{"id": "c00000000004", "name": "aaaaaaaaaaa4", "owner": "111111111111", "kind": "term", "label": "Widget", "text": "A widget is a thing.", "retired": ["gadget"]}
	]}`)
	return dir
}

func TestFR1_S10_UnitsReadAndAttached(t *testing.T) {
	dir := setupUnitsSpec(t)

	g, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}

	if len(g.Units) != 1 {
		t.Fatalf("project units = %d, want 1", len(g.Units))
	}
	pu := g.Units[0]
	if pu.ID != "c00000000001" || pu.Kind != "exit_code" || pu.Text != "success" || pu.Owner != "72c63b50a370" || pu.Module != "" {
		t.Errorf("project unit = %+v", pu)
	}
	if v, _ := pu.Fields["value"].(float64); v != 0 || pu.Fields["label"] != "ok" {
		t.Errorf("project unit fields = %v, want value 0 and label ok", pu.Fields)
	}

	if len(g.Modules) != 1 {
		t.Fatalf("modules = %d", len(g.Modules))
	}
	mu := g.Modules[0].Units
	if len(mu) != 3 {
		t.Fatalf("module units = %d, want 3", len(mu))
	}
	wantIDs := []string{"c00000000002", "c00000000003", "c00000000004"}
	wantOwners := []string{"aabbccddeeff", "ccccccccccc1", "111111111111"}
	wantKinds := []string{"statement", "statement", "term"}
	for i, u := range mu {
		if u.ID != wantIDs[i] || u.Owner != wantOwners[i] || u.Kind != wantKinds[i] || u.Module != "alpha" {
			t.Errorf("module unit %d = %+v, want id %s owner %s kind %s module alpha", i, u, wantIDs[i], wantOwners[i], wantKinds[i])
		}
	}
	if mu[2].Text != "A widget is a thing." || mu[2].Fields["label"] != "Widget" {
		t.Errorf("term unit = %+v", mu[2])
	}

	if len(g.UnitsByID) != 4 {
		t.Fatalf("UnitsByID = %d entries, want 4", len(g.UnitsByID))
	}
	for _, id := range append([]string{"c00000000001"}, wantIDs...) {
		if g.UnitsByID[id] == nil || g.UnitsByID[id].ID != id {
			t.Errorf("UnitsByID[%s] = %v", id, g.UnitsByID[id])
		}
	}

	// The leaf of an ordered owner is handed on as bytes, whole.
	if got := g.Modules[0].Content["arch_comp.md"]; !strings.Contains(got, "[[c00000000003|u]]") {
		t.Errorf("leaf content = %q, want the raw unit item kept", got)
	}
}

func TestFR1_S10_UnitsAbsentReadsAsBefore(t *testing.T) {
	g, err := ReadSpec(setupMultiModuleSpec(t))
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}
	if len(g.Units) != 0 || len(g.UnitsByID) != 0 {
		t.Errorf("units = %d, by id = %d, want none", len(g.Units), len(g.UnitsByID))
	}
	for _, m := range g.Modules {
		if len(m.Units) != 0 {
			t.Errorf("module %s units = %d, want none", m.Module.Name, len(m.Units))
		}
	}
}

func TestFR1_S10_MalformedModuleUnitsFile(t *testing.T) {
	dir := setupUnitsSpec(t)
	writeFile(t, filepath.Join(dir, "alpha"), "claims.json", "{not json")

	g, err := ReadSpec(dir)
	if err == nil || g != nil {
		t.Fatalf("ReadSpec = %v, %v; want nil graph and an error", g, err)
	}
	for _, want := range []string{"claims.json", `"alpha"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}

func TestFR1_S10_MalformedProjectUnitsFile(t *testing.T) {
	dir := setupUnitsSpec(t)
	writeFile(t, dir, "claims.json", `{"units": "nope"}`)

	_, err := ReadSpec(dir)
	if err == nil || !strings.Contains(err.Error(), filepath.Join(dir, "claims.json")) {
		t.Fatalf("error = %v, want one naming the project claims.json", err)
	}
}

func TestFR1_UnitsFileNameComesFromProfile(t *testing.T) {
	dir := setupUnitsSpec(t)
	def, err := os.ReadFile(filepath.Join("..", "schema", "defaultProfile.json"))
	if err != nil {
		t.Fatal(err)
	}
	custom := strings.Replace(string(def), `"file": "claims.json"`, `"file": "units.json"`, 1)
	if custom == string(def) {
		t.Fatal("default profile no longer names claims.json; update the fixture")
	}
	writeFile(t, dir, "profile.json", custom)
	if err := os.Rename(filepath.Join(dir, "claims.json"), filepath.Join(dir, "units.json")); err != nil {
		t.Fatal(err)
	}
	// The module's claims.json is not the units file under this profile.
	writeFile(t, filepath.Join(dir, "alpha"), "claims.json", "{not json")

	g, err := ReadSpec(dir)
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}
	if len(g.Units) != 1 || g.Units[0].ID != "c00000000001" {
		t.Errorf("project units = %+v, want the one read from units.json", g.Units)
	}
	if len(g.Modules[0].Units) != 0 {
		t.Errorf("module units = %d, want none (no units.json beside module.json)", len(g.Modules[0].Units))
	}
}
