package validator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dmitriyb/spexmachina/internal/perf"
	"github.com/dmitriyb/spexmachina/schema"
)

// REQ-3: DAG checking — build dependency graphs from module, requirement, and
// component references, detect cycles, report full cycle paths.

func TestREQ3_ValidDAGReturnsNoErrors(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_valid"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors for valid DAG, got %d: %v", len(errs), errs)
	}
}

func TestREQ3_ModuleDependencyCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_module_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected cycle error for module dependencies, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "module dependency cycle") {
			found = true
			if !strings.Contains(e.Message, "alpha") || !strings.Contains(e.Message, "beta") {
				t.Fatalf("cycle path should mention both modules, got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected module dependency cycle error, got: %v", errs)
	}
}

func TestREQ3_RequirementDependencyCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_req_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected cycle error for requirement dependencies, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "requirement dependency cycle") {
			found = true
			if !strings.Contains(e.Path, "core/module.json") {
				t.Fatalf("expected path to reference core/module.json, got: %s", e.Path)
			}
		}
	}
	if !found {
		t.Fatalf("expected requirement dependency cycle error, got: %v", errs)
	}
}

func TestREQ3_ComponentDependencyCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_comp_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected cycle error for component dependencies, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "component dependency cycle") {
			found = true
			if !strings.Contains(e.Message, "Parser") || !strings.Contains(e.Message, "Lexer") {
				t.Fatalf("cycle path should mention both components, got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected component dependency cycle error, got: %v", errs)
	}
}

func TestREQ3_CyclePathIncludesAllNodes(t *testing.T) {
	// The 3-node requirement cycle should include all three titles in the path.
	errs := CheckDAG(filepath.Join("testdata", "dag_req_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected cycle errors, got none")
	}
	msg := errs[0].Message
	for _, title := range []string{"Feature A", "Feature B", "Feature C"} {
		if !strings.Contains(msg, title) {
			t.Fatalf("cycle path should include %q, got: %s", title, msg)
		}
	}
}

func TestREQ3_AllDAGErrorsTagged(t *testing.T) {
	dirs := []string{"dag_module_cycle", "dag_req_cycle", "dag_comp_cycle"}
	for _, dir := range dirs {
		t.Run(dir, func(t *testing.T) {
			errs := CheckDAG(filepath.Join("testdata", dir))
			for _, e := range errs {
				if e.Check != "dag" {
					t.Fatalf("expected check=dag, got %q for error: %v", e.Check, e)
				}
				if e.Severity != "error" {
					t.Fatalf("expected severity=error, got %q for error: %v", e.Severity, e)
				}
			}
		})
	}
}

// D9: Acyclicity over profile-declared edges — the DAG check enforces
// acyclicity over every edge kind the resolved profile declares that is not
// marked cyclic: true, not over a fixed edge set. A profile declaring an
// "endpoint" type carrying a "serves" edge to other endpoints exercises that
// with a graph the three built-in fast paths never walk.
func TestREQ3_ProfileDeclaredEdgeCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_edge_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected a cycle error for the profile-declared serves edge, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "serves cycle") {
			found = true
			if !strings.Contains(e.Message, "Get widget") || !strings.Contains(e.Message, "Give widget") {
				t.Fatalf("cycle path should name both endpoints, got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a serves cycle error, got: %v", errs)
	}
}

// D9 variant: the same loop, but the profile marks the serves edge
// cyclic: true — a cyclic edge is descriptive, exempt from the cycle check,
// so the same data validates with zero DAG errors.
func TestREQ3_ProfileDeclaredEdgeCyclicExempt(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_edge_cyclic_exempt"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors for a cyclic-exempt profile-declared edge, got %d: %v", len(errs), errs)
	}
}

// A built-in reference kind (uses) marked cyclic: true in the resolved
// profile is exempt from the cycle check the same way a profile-declared
// edge is: the flag applies uniformly, not only to graphs built generically.
// requires_module carries no such capability — it is the frame's own fixed
// edge, never sourced by a declarable field (schema.deriveEdges), so it is
// always cycle-checked and cannot be exempted by any profile.
func TestREQ3_BuiltinEdgeCyclicExempt(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_builtin_exempt"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors when uses is marked cyclic: true, got %d: %v", len(errs), errs)
	}
}

// A profile whose field declarations omit a built-in reference kind (here,
// uses on component) must not have that graph built and walked anyway: the
// checker holds no fixed edge list of its own, so a kind the resolved
// profile omits entirely gets no graph, the same as one it declares
// cyclic: true. requires_module is exempt from this too, in the opposite
// direction: module is never a declarable node type, so no profile can omit
// it either — it is unconditionally present in every resolved profile's
// derived edge view (schema.deriveEdges).
func TestREQ3_BuiltinEdgeUndeclaredNotChecked(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_omits_builtin_edges"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors when the profile omits uses from component's declared fields, got %d: %v", len(errs), errs)
	}
}

// Profile.Validate rejects a node type named "module", so no resolved
// profile can carry a declared requires_module field. edgeActive still
// must not depend on that: the derived Edges view is plain data, and a
// hand-built profile can list a declared, exemptable requires_module entry
// ahead of the frame's own. If edgeActive returned on the first matching
// entry, the declared one would silently shadow the frame's guarantee that
// requires_module is always cycle-checked, so it resolves the pair itself.
func TestREQ3_RequiresModuleNotShadowedByDeclaredField(t *testing.T) {
	profile := &schema.Profile{
		Edges: []schema.Edge{
			{Kind: "requires_module", From: []string{"module"}, To: []string{"module"}, CyclicFrom: map[string]bool{"module": true}},
			{Kind: "requires_module", From: []string{"module"}, To: []string{"module"}, CyclicFrom: map[string]bool{}},
		},
	}
	if !edgeActive(profile, "requires_module", "module") {
		t.Fatal("requires_module from module must always be active, regardless of a shadowing declared edge ahead of the frame's own")
	}
}

// D9 variant: a profile-declared uses edge sourced from data_flow, not
// component. checkComponentDAG's built-in fast path only walks uses from
// components, so builtinDAGEdgeCoverage must not claim data_flow as covered
// by it — otherwise a data_flow-to-data_flow uses cycle is excluded from
// the generic path and walked by nothing at all.
func TestREQ3_ProfileDeclaredDataFlowUsesEdgeCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_data_flow_uses_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected a cycle error for the data_flow-sourced uses edge, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "uses cycle") {
			found = true
			if !strings.Contains(e.Path, "alpha/module.json:/data_flows") {
				t.Fatalf("expected path to reference alpha/module.json:/data_flows, got: %s", e.Path)
			}
			if !strings.Contains(e.Message, "Flow A") || !strings.Contains(e.Message, "Flow B") {
				t.Fatalf("cycle path should name both data flows, got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a uses cycle error, got: %v", errs)
	}
}

// The cyclic exemption is per declaring type, not per edge kind: component
// and data_flow both declare a "uses" field, component's marked cyclic:true
// and data_flow's not. Before schema.deriveEdges tracked the flag per
// declaring type, whichever type's field the profile happened to list first
// decided the exemption for both — here component sorts/declares first, so
// the bug would have exempted data_flow's cycle too. This fixture pins that
// component's self-cycle is exempt while data_flow's own is still caught.
func TestREQ3_CyclicExemptionIsPerDeclaringType(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_profile_cyclic_per_declaring_type"))

	for _, e := range errs {
		if strings.Contains(e.Message, "Comp A") || strings.Contains(e.Message, "Comp B") {
			t.Fatalf("component's uses cycle should be exempt (cyclic: true), got: %v", e)
		}
	}

	found := false
	for _, e := range errs {
		if strings.Contains(e.Message, "uses cycle") && strings.Contains(e.Message, "Flow A") && strings.Contains(e.Message, "Flow B") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a data_flow uses cycle error (not cyclic-exempt), got: %v", errs)
	}
}

// The default profile declares "requirement" at both scopes under one
// shared depends_on edge: checkRequirementDAG only walks each module's own
// requirements, so a cycle among project.json's top-level requirements must
// fall through to the generic path rather than be dropped alongside the
// module-scoped occurrence builtinDAGEdgeCoverage marks covered.
func TestREQ3_ProjectRequirementDependencyCycle(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_project_req_cycle"))
	if len(errs) == 0 {
		t.Fatal("expected a cycle error for project-scoped requirement dependencies, got none")
	}
	found := false
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q", e.Check)
		}
		if strings.Contains(e.Message, "depends_on cycle") {
			found = true
			if e.Path != "project.json:/requirements" {
				t.Fatalf("expected path project.json:/requirements, got: %s", e.Path)
			}
			if !strings.Contains(e.Message, "Project requirement A") || !strings.Contains(e.Message, "Project requirement B") {
				t.Fatalf("cycle path should name both project requirement titles, got: %s", e.Message)
			}
		}
	}
	if !found {
		t.Fatalf("expected a depends_on cycle error, got: %v", errs)
	}
	if len(errs) != 1 {
		t.Fatalf("expected exactly one cycle error (no double-report from a module-scope fast path), got %d: %v", len(errs), errs)
	}
}

// E1: Module with empty arrays — no requirements, components or
// test_sections means no edges to form cycles. The IDValidator half of the
// same Given is TestREQ5_EmptyArraysReturnsEmpty in id_validator_test.go.
func TestREQ3_EmptyArraysNoErrors(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "empty_arrays"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors for module with empty arrays, got %d: %v", len(errs), errs)
	}
}

// E3: Large graph performance — 50 modules, each with 20 requirements and 10
// components, forming a deep but acyclic dependency chain, completes in
// under 100ms and returns zero errors.
func TestREQ3_LargeGraphPerformance(t *testing.T) {
	const numModules = 50
	const numRequirements = 20
	const numComponents = 10

	dir := t.TempDir()
	proj := schema.Project{Name: "perf-dag-test"}

	var prevModuleID string
	for m := 0; m < numModules; m++ {
		modName := fmt.Sprintf("module%03d", m)
		modID := schema.IdentityHash("module", modName)
		mod := schema.Module{
			ID:   modID,
			Name: modName,
			Path: modName,
		}
		if prevModuleID != "" {
			mod.RequiresModule = []string{prevModuleID}
		}
		proj.Modules = append(proj.Modules, mod)
		prevModuleID = modID

		spec := schema.ModuleSpec{Name: modName}

		var prevReqID string
		for r := 0; r < numRequirements; r++ {
			reqName := fmt.Sprintf("req%03d", r)
			reqID := schema.IdentityHash(modName, "requirement", reqName)
			req := schema.ModuleRequirement{
				ID:     reqID,
				PreqID: schema.IdentityHash("project", "requirement", "root"),
				Type:   "functional",
				Title:  reqName,
			}
			if prevReqID != "" {
				req.DependsOn = []string{prevReqID}
			}
			spec.Requirements = append(spec.Requirements, req)
			prevReqID = reqID
		}

		var prevCompID string
		for c := 0; c < numComponents; c++ {
			compName := fmt.Sprintf("comp%03d", c)
			compID := schema.IdentityHash(modName, "component", compName)
			comp := schema.Component{
				ID:   compID,
				Name: compName,
			}
			if prevCompID != "" {
				comp.Uses = []string{prevCompID}
			}
			spec.Components = append(spec.Components, comp)
			prevCompID = compID
		}

		modDir := filepath.Join(dir, modName)
		if err := os.MkdirAll(modDir, 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		specData, err := json.Marshal(spec)
		if err != nil {
			t.Fatalf("marshal module: %v", err)
		}
		writeFile(t, modDir, "module.json", string(specData))
	}

	proj.Requirements = []schema.Requirement{{
		ID:    schema.IdentityHash("project", "requirement", "root"),
		Type:  "functional",
		Title: "root",
	}}

	projData, err := json.Marshal(proj)
	if err != nil {
		t.Fatalf("marshal project: %v", err)
	}
	writeProject(t, dir, string(projData))

	var errs []ValidationError
	perf.Within(t, 100*time.Millisecond, func() {
		errs = CheckDAG(dir)
	})

	if len(errs) > 0 {
		t.Fatalf("expected no errors, got %d: %v", len(errs), errs)
	}
}

func TestREQ3_SelfValidateDAG(t *testing.T) {
	specDir := filepath.Join("..", "spec")
	errs := CheckDAG(specDir)
	if len(errs) > 0 {
		t.Fatalf("spex-machina's own spec should have no DAG cycles, got %d errors: %v", len(errs), errs)
	}
}

func TestREQ3_DetectCyclesUnit(t *testing.T) {
	tests := []struct {
		name      string
		adj       map[string][]string
		wantCount int
	}{
		{
			name:      "no edges",
			adj:       map[string][]string{"a": {}, "b": {}, "c": {}},
			wantCount: 0,
		},
		{
			name:      "linear chain",
			adj:       map[string][]string{"a": {"b"}, "b": {"c"}, "c": {}},
			wantCount: 0,
		},
		{
			name:      "self loop",
			adj:       map[string][]string{"a": {"a"}},
			wantCount: 1,
		},
		{
			name:      "two node cycle",
			adj:       map[string][]string{"a": {"b"}, "b": {"a"}},
			wantCount: 1,
		},
		{
			name:      "diamond no cycle",
			adj:       map[string][]string{"a": {"b", "c"}, "b": {"d"}, "c": {"d"}, "d": {}},
			wantCount: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cycles := detectStringCycles(tt.adj)
			if len(cycles) != tt.wantCount {
				t.Fatalf("want %d cycles, got %d: %v", tt.wantCount, len(cycles), cycles)
			}
		})
	}
}

// TestREQ3_D7_CyclesInMultipleGraphsReportedIndependently pins the
// scenario the graph-structure leaf carried as "no implementing test": one
// spec holding a module cycle (alpha <-> beta) AND a requirement cycle
// inside alpha yields at least one error per graph, each tagged with its
// own graph kind — the checker does not stop at the first cycle it finds.
func TestREQ3_D7_CyclesInMultipleGraphsReportedIndependently(t *testing.T) {
	errs := CheckDAG(filepath.Join("testdata", "dag_two_graph_cycles"))
	var moduleCycle, requirementCycle bool
	for _, e := range errs {
		if e.Check != "dag" {
			t.Fatalf("expected check=dag, got %q: %s", e.Check, e.Message)
		}
		switch {
		case strings.HasPrefix(e.Message, "module dependency cycle:"):
			moduleCycle = true
			if !strings.Contains(e.Message, "alpha") || !strings.Contains(e.Message, "beta") {
				t.Fatalf("module cycle path should name alpha and beta, got: %s", e.Message)
			}
		case strings.HasPrefix(e.Message, "requirement dependency cycle:"):
			requirementCycle = true
			if !strings.Contains(e.Message, "Feature A") || !strings.Contains(e.Message, "Feature B") {
				t.Fatalf("requirement cycle path should name both requirements, got: %s", e.Message)
			}
		}
	}
	if !moduleCycle || !requirementCycle {
		t.Fatalf("want one module-graph and one requirement-graph cycle error, got module=%v requirement=%v in: %v",
			moduleCycle, requirementCycle, errs)
	}
}

// Profile format version 3's seventh reference kind, owner, is declared
// cyclic: true by the default profile at both scopes its unit type is
// declared at, so it builds no graph: no generic edge for it survives
// extraCycleEdgesForScope, and edgeActive treats it as exempt. The other
// default reference kinds that can close a loop stay checked.
func TestREQ3_OwnerEdgeCyclicExemptUnderDefaultProfile(t *testing.T) {
	profile := schema.DefaultProfile()
	for _, scope := range []string{"module", "project"} {
		for _, e := range extraCycleEdgesForScope(profile, scope) {
			if e.Kind == "owner" {
				t.Fatalf("owner is declared cyclic: true, but %s-scope generic walk still carries it: %+v", scope, e)
			}
		}
	}
	if edgeActive(profile, "owner", "claim") {
		t.Fatal("owner from claim must be exempt (cyclic: true) under the default profile")
	}
	for _, kind := range []string{"depends_on", "uses"} {
		from := map[string]string{"depends_on": "requirement", "uses": "component"}[kind]
		if !edgeActive(profile, kind, from) {
			t.Fatalf("%s from %s must stay cycle-checked under the default profile", kind, from)
		}
	}
}

// End to end: units whose owners point at each other close a loop in the
// cardinality-one owner reference. Under the default profile (owner declared
// cyclic: true) CheckDAGFS reports nothing for them, while a depends_on loop
// beside them is still reported; with a profile that redeclares owner
// without cyclic: true, the same data is reported — the scalar owner hash is
// read as a one-element target list, so the exemption is what silences it.
func TestREQ3_OwnerLoopNotReported(t *testing.T) {
	mod := func(reqs string) []byte {
		return []byte(`{"name":"alpha","requirements":[` + reqs + `],
"claims":[
 {"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"x"},
 {"id":"bbbbbbbbbbbb","name":"123456789abc","owner":"aaaaaaaaaaaa","text":"y"}]}`)
	}
	project := []byte(`{"name":"p","modules":[{"id":"000000000001","name":"alpha","path":"alpha"}]}`)

	errs := CheckDAGFS(MemFS{"project.json": project, "alpha/module.json": mod("")})
	if len(errs) != 0 {
		t.Fatalf("an owner loop must build no graph, got: %v", errs)
	}

	cyc := `{"id":"000000000011","name":"R1","type":"functional","depends_on":["000000000012"]},
{"id":"000000000012","name":"R2","type":"functional","depends_on":["000000000011"]}`
	errs = CheckDAGFS(MemFS{"project.json": project, "alpha/module.json": mod(cyc)})
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "requirement dependency cycle") {
		t.Fatalf("want exactly the requirement cycle, got: %v", errs)
	}
}

// The counterpart that makes TestREQ3_OwnerLoopNotReported prove the
// exemption: a cardinality-one reference not marked cyclic: true is
// cycle-checked like any other, its scalar identity hash read as a
// one-element target list.
func TestREQ3_ScalarReferenceLoopReportedWithoutCyclic(t *testing.T) {
	project := []byte(`{"name":"p","modules":[{"id":"000000000001","name":"alpha","path":"alpha"}]}`)
	module := []byte(`{"name":"alpha","claims":[
 {"id":"aaaaaaaaaaaa","name":"0123456789ab","owner":"bbbbbbbbbbbb","text":"x"},
 {"id":"bbbbbbbbbbbb","name":"123456789abc","owner":"aaaaaaaaaaaa","text":"y"}]}`)
	profile := []byte(`{"profile_version":3,"node_types":[{"name":"claim","plural_key":"claims","scope":"module","fields":[
 {"name":"owner","kind":"reference","any_type":true,"cardinality":"one"}]}]}`)

	errs := CheckDAGFS(MemFS{"project.json": project, "alpha/module.json": module, "profile.json": profile})
	if len(errs) != 1 || !strings.Contains(errs[0].Message, "owner cycle") {
		t.Fatalf("want exactly one owner cycle once cyclic: true is removed, got: %v", errs)
	}
}
