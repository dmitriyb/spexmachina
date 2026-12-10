package merkle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

// Identity hashes of the units the S13 fixture carries, and of the alpha
// nodes they hang on. They are the same derivations setupSpecDir uses.
var (
	unitReqOwned  = schema.IdentityHash("alpha", "claim", "req-owned")
	unitCompOwned = schema.IdentityHash("alpha", "claim", "comp-owned")
	unitModOwned  = schema.IdentityHash("alpha", "claim", "mod-owned")
)

// stampSpecVersion2 declares spec_version 2 in dir's project.json, the version
// at which a spec may hold claims.json.
func stampSpecVersion2(t *testing.T, dir string) {
	t.Helper()
	data := readBytes(t, dir, "project.json")
	if !strings.HasPrefix(string(data), "{") {
		t.Fatalf("project.json does not start with an object: %q", data)
	}
	writeFile(t, dir, "project.json", `{"spec_version": 2,`+string(data[1:]))
}

// unitsFixture extends setupSpecDir at spec_version 2 with alpha/claims.json:
// one unit owned by an alpha requirement, one owned by Comp1 and listed in
// arch_comp1.md as a unit item, one owned by the alpha module. The Comp1-owned
// unit's text links the requirement-owned one.
type unitsFixture struct {
	dir                             string
	alphaMod, alphaReq1, alphaComp1 string
	reqText, compText, modText      string
	alphaModID                      string
	betaModID                       string
}

func newUnitsFixture(t *testing.T) *unitsFixture {
	t.Helper()
	dir := setupSpecDir(t)
	stampSpecVersion2(t, dir)
	f := &unitsFixture{
		dir:        dir,
		alphaModID: schema.IdentityHash("module", "Alpha"),
		betaModID:  schema.IdentityHash("module", "Beta"),
		alphaReq1:  schema.IdentityHash("alpha", "requirement", "Alpha req 1"),
		alphaComp1: schema.IdentityHash("alpha", "component", "Comp1"),
		reqText:    "The requirement-owned statement.",
		compText:   "The component-owned statement links [[" + unitReqOwned + "]].",
		modText:    "The module-owned statement.",
	}
	f.write(t)
	return f
}

// write (re)writes alpha/claims.json from the fixture's current unit texts and
// arch_comp1.md with its unit item.
func (f *unitsFixture) write(t *testing.T) {
	t.Helper()
	alpha := filepath.Join(f.dir, "alpha")
	claims := `{"units": [
		{"id": "` + unitReqOwned + `", "name": "` + unitReqOwned + `", "owner": "` + f.alphaReq1 + `", "text": "` + f.reqText + `"},
		{"id": "` + unitCompOwned + `", "name": "` + unitCompOwned + `", "owner": "` + f.alphaComp1 + `", "text": "` + f.compText + `"},
		{"id": "` + unitModOwned + `", "name": "` + unitModOwned + `", "owner": "` + f.alphaModID + `", "text": "` + f.modText + `"}
	]}`
	writeFile(t, alpha, "claims.json", claims)
	writeFile(t, alpha, "arch_comp1.md", "# Comp1 architecture\n\nSteps:\n\n- [["+unitCompOwned+"]]\n- A sentence mentioning [["+unitReqOwned+"]] inline.\n")
}

func (f *unitsFixture) build(t *testing.T) map[string]string {
	t.Helper()
	root, err := BuildTree(f.dir)
	must(t, err)
	hashes := map[string]string{}
	collectHashesByKey(root, hashes)
	return hashes
}

func readBytes(t *testing.T, path ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(path...))
	must(t, err)
	return b
}

func TestS13_BuildTree_UnitsAreLeavesAndCarriersCompose(t *testing.T) {
	f := newUnitsFixture(t)
	root, err := BuildTree(f.dir)
	must(t, err)

	alpha := findChild(t, root, f.alphaModID)
	for _, id := range []string{unitReqOwned, unitCompOwned, unitModOwned} {
		u := findChild(t, alpha, id)
		if u.Type != "leaf" || u.NodeType != "claim" || u.Module != f.alphaModID {
			t.Errorf("unit %s: got type=%q node_type=%q module=%q, want leaf/claim/%s", id, u.Type, u.NodeType, u.Module, f.alphaModID)
		}
	}

	hReq := findChild(t, alpha, unitReqOwned).Hash
	hComp := findChild(t, alpha, unitCompOwned).Hash
	hMod := findChild(t, alpha, unitModOwned).Hash

	wantComp := HashComposedLeaf(readBytes(t, f.dir, "alpha", "arch_comp1.md"), []string{hComp})
	if got := findChild(t, alpha, f.alphaComp1).Hash; got != wantComp {
		t.Errorf("Comp1 hash = %s, want composed %s", got, wantComp)
	}
	wantMeta := HashComposedLeaf(readBytes(t, f.dir, "alpha", "module.json"), []string{hMod})
	if got := findChild(t, alpha, "meta/"+f.alphaModID).Hash; got != wantMeta {
		t.Errorf("meta/alpha hash = %s, want composed %s", got, wantMeta)
	}
	// The requirement's serialised fields under the default declarations:
	// zero-value and undeclared fields (title) are excluded, keys sorted.
	reqJSON, err := json.Marshal(map[string]any{"id": f.alphaReq1, "type": "functional", "preq_id": fixtureProjReq1ID})
	must(t, err)
	wantReq := HashComposedLeaf(reqJSON, []string{hReq})
	if got := findChild(t, alpha, f.alphaReq1).Hash; got != wantReq {
		t.Errorf("requirement hash = %s, want composed %s", got, wantReq)
	}
	// The unit's own leaf hash is HashBytes of its serialised fields.
	unitJSON, err := json.Marshal(map[string]any{"id": unitReqOwned, "name": unitReqOwned, "owner": f.alphaReq1, "text": f.reqText})
	must(t, err)
	if hReq != HashBytes(unitJSON) {
		t.Errorf("unit leaf hash = %s, want %s", hReq, HashBytes(unitJSON))
	}
}

func TestS13_BuildTree_UnitEditReach(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(f *unitsFixture)
		moved []string // keys whose hash must move
	}{
		{
			"comp-owned unit",
			func(f *unitsFixture) { f.compText = "Edited component statement." },
			[]string{unitCompOwned, schema.IdentityHash("alpha", "component", "Comp1")},
		},
		{
			"requirement-owned unit",
			func(f *unitsFixture) { f.reqText = "Edited requirement statement." },
			[]string{unitReqOwned, schema.IdentityHash("alpha", "requirement", "Alpha req 1")},
		},
		{
			"module-owned unit",
			func(f *unitsFixture) { f.modText = "Edited module statement." },
			[]string{unitModOwned, "meta/" + schema.IdentityHash("module", "Alpha")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newUnitsFixture(t)
			before := f.build(t)
			rootBefore, err := BuildTree(f.dir)
			must(t, err)
			beta := findChild(t, rootBefore, f.betaModID).Hash

			tt.edit(f)
			f.write(t)
			rootAfter, err := BuildTree(f.dir)
			must(t, err)
			after := map[string]string{}
			collectHashesByKey(rootAfter, after)

			wantMoved := map[string]bool{}
			for _, k := range tt.moved {
				wantMoved[k] = true
			}
			for k, h := range before {
				switch k {
				case "project", f.alphaModID:
					continue // interiors move with their leaves
				}
				moved := after[k] != h
				if moved != wantMoved[k] {
					t.Errorf("key %s: moved=%v, want %v", k, moved, wantMoved[k])
				}
			}
			if got := findChild(t, rootAfter, f.betaModID).Hash; got != beta {
				t.Errorf("beta module hash moved: %s -> %s", beta, got)
			}
		})
	}
}

func TestS13_BuildTree_ProjectUnits(t *testing.T) {
	dir := setupSpecDir(t)
	stampSpecVersion2(t, dir)
	projUnit := schema.IdentityHash("project", "claim", "p1")
	writeFile(t, dir, "claims.json", `{"units": [{"id": "`+projUnit+`", "name": "`+projUnit+`", "owner": "`+fixtureProjReq1ID+`", "text": "Project unit."}]}`)

	root, err := BuildTree(dir)
	must(t, err)
	u := findChild(t, root, projUnit)
	if u.NodeType != "claim" || u.Module != "" || u.Type != "leaf" {
		t.Errorf("project unit: got %+v", u)
	}
	bare, err := BuildTree(setupSpecDir(t))
	must(t, err)
	if findChild(t, root, fixtureProjReq1ID).Hash == findChild(t, bare, fixtureProjReq1ID).Hash {
		t.Error("project requirement hash did not compose its owned project unit")
	}
	// meta/project stays the bytes of project.json alone.
	if got, want := findChild(t, root, "meta/project").Hash, HashBytes(readBytes(t, dir, "project.json")); got != want {
		t.Errorf("meta/project = %s, want %s", got, want)
	}
}

func TestS13_BuildTree_UnitItemsReferenceUnitsFromElsewhere(t *testing.T) {
	f := newUnitsFixture(t)
	beta := filepath.Join(f.dir, "beta")
	// Beta's component lists the alpha module-owned unit.
	writeFile(t, beta, "arch_beta.md", "# Beta architecture\n\n- [["+unitModOwned+"]]\n")
	root, err := BuildTree(f.dir)
	must(t, err)
	betaComp := schema.IdentityHash("beta", "component", "BetaComp")
	hUnit := findChild(t, findChild(t, root, f.alphaModID), unitModOwned).Hash
	want := HashComposedLeaf(readBytes(t, beta, "arch_beta.md"), []string{hUnit})
	if got := findChild(t, findChild(t, root, f.betaModID), betaComp).Hash; got != want {
		t.Errorf("beta component = %s, want %s", got, want)
	}
}

func TestE1_BuildTree_UnitsFileErrors(t *testing.T) {
	dir := setupSpecDir(t)
	stampSpecVersion2(t, dir)
	writeFile(t, filepath.Join(dir, "alpha"), "claims.json", "{not json")
	_, err := BuildTree(dir)
	if err == nil || !strings.Contains(err.Error(), "claims.json") {
		t.Fatalf("want error naming claims.json, got %v", err)
	}
}

func TestS14_BuildTree_NoUnitsFileHashesAsBefore(t *testing.T) {
	dir := setupSpecDir(t)
	root, err := BuildTree(dir)
	must(t, err)

	var walk func(n *Node)
	walk = func(n *Node) {
		if n.NodeType == "claim" {
			t.Errorf("claim leaf %s without a units file", n.Key)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)

	alpha := findChild(t, root, schema.IdentityHash("module", "Alpha"))
	for key, file := range map[string]string{
		schema.IdentityHash("alpha", "component", "Comp1"):    "arch_comp1.md",
		schema.IdentityHash("alpha", "component", "Comp2"):    "arch_comp2.md",
		schema.IdentityHash("alpha", "test_section", "Test1"): "test_comp1.md",
		"meta/" + schema.IdentityHash("module", "Alpha"):      "module.json",
	} {
		want, err := HashFile(filepath.Join(dir, "alpha", file))
		must(t, err)
		if got := findChild(t, alpha, key).Hash; got != want {
			t.Errorf("%s = %s, want plain file hash %s", key, got, want)
		}
	}
}
