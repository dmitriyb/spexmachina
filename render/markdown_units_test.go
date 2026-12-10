package render

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

// migratedSpec builds a spec_version 2 fixture in the shape the format
// conformance baselines have: a module whose component and data flow are
// ordered leaves of units and steps, a requirement owning a statement and a
// rationale with a trailing list, an api whose units fill slots, a term and a
// data unit, and an exit code owned by a node absent from the graph.
func migratedSpec(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "project.json", `{
		"name": "p", "description": "Project desc.", "spec_version": 2,
		"requirements": [{"id": "112233445566", "type": "functional", "name": "R", "description": "r"}],
		"modules": [{"id": "111111111111", "name": "alpha", "path": "alpha", "description": "Alpha"}]
	}`)
	writeFile(t, dir, "claims.json", `{"units": [
		{"id": "e00000000001", "name": "aaaaaaaaaaa1", "owner": "ABSENT", "kind": "exit_code", "label": "exit 0", "value": 0, "text": "success"}
	]}`)
	alpha := filepath.Join(dir, "alpha")
	if err := os.MkdirAll(alpha, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, alpha, "module.json", `{
		"name": "alpha", "description": "Alpha module",
		"requirements": [{"id": "aabbccddeeff", "type": "functional", "name": "Req", "description": "A req", "preq_id": "112233445566"}],
		"apis": [{"id": "a00000000001", "name": "spex run", "group": "cli", "description": "Runs.", "provided_by": ["ccccccccccc1"]}],
		"components": [{"id": "ccccccccccc1", "name": "Comp", "description": "c", "content": "arch_comp.md", "implements": ["aabbccddeeff"]}],
		"data_flows": [{"id": "d00000000001", "name": "Flow", "description": "f", "content": "flow_f.md"}]
	}`)
	writeFile(t, alpha, "arch_comp.md", "# Totally Different Title\n\n## Responsibilities\n\n"+
		"- [[c00000000003|label]]\n"+
		"- Check [[c00000000005]] before [[ccccccccccc1]] writes.\n"+
		"- [[c00000000006]]\n"+
		"- [[c00000000007]]\n"+
		"\n### Sub heading\n\n- [[c00000000008]]\n")
	writeFile(t, alpha, "flow_f.md", "# Flow\n\n## Steps\n\n- Emit [[c00000000005]] — [[c00000000003]], [[c00000000009]]\n")
	writeFile(t, alpha, "claims.json", `{"units": [
		{"id": "c00000000002", "name": "aaaaaaaaaaa2", "owner": "aabbccddeeff", "text": "The requirement statement."},
		{"id": "c00000000010", "name": "aaaaaaaaaa10", "owner": "aabbccddeeff", "kind": "rationale", "text": "Because of [[c00000000005]] reasons. — [[c00000000003]], [[c00000000009]]"},
		{"id": "c00000000003", "name": "aaaaaaaaaaa3", "owner": "ccccccccccc1", "text": "The component statement."},
		{"id": "c00000000005", "name": "aaaaaaaaaaa5", "owner": "111111111111", "kind": "term", "label": "Widget", "text": "A widget is a thing."},
		{"id": "c00000000006", "name": "aaaaaaaaaaa6", "owner": "ccccccccccc1", "kind": "data", "lang": "json", "text": "{\n  \"a\": 1\n}"},
		{"id": "c00000000007", "name": "aaaaaaaaaaa7", "owner": "ccccccccccc1", "text": "Exit with [[e00000000001]]."},
		{"id": "c00000000008", "name": "aaaaaaaaaaa8", "owner": "ccccccccccc1", "text": "Sub item."},
		{"id": "c00000000009", "name": "aaaaaaaaaaa9", "owner": "d00000000001", "text": "Flow statement."},
		{"id": "c00000000011", "name": "aaaaaaaaaa11", "owner": "a00000000001", "slot": "options", "text": "--fast"},
		{"id": "c00000000012", "name": "aaaaaaaaaa12", "owner": "a00000000001", "slot": "usage", "kind": "data", "lang": "sh", "text": "spex run"},
		{"id": "c00000000013", "name": "aaaaaaaaaa13", "owner": "111111111111", "text": "A module-owned statement."}
	]}`)
	return dir
}

func renderMigrated(t *testing.T) string {
	t.Helper()
	g, err := ReadSpec(migratedSpec(t))
	if err != nil {
		t.Fatalf("ReadSpec: %v", err)
	}
	var buf bytes.Buffer
	if err := RenderMarkdown(g, &buf); err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	return buf.String()
}

// A migrated module renders as text — the whole document pinned.
func TestFR1_Units_MigratedModuleRendersAsText(t *testing.T) {
	// The exit code is owned by a node that does not exist in the graph
	// (ABSENT), so it renders nowhere: only owned units are shown.
	want := "# p\n\nProject desc.\n\n" +
		"## Requirements\n\n### Functional\n\n- FR1: R — r\n\n" +
		"## Module: alpha\n\nAlpha module\n\n" +
		"- A widget is a thing.\n- A module-owned statement.\n\n" +
		"### Requirements\n\n" +
		"- FR1: Req — A req\n" +
		"  - The requirement statement.\n" +
		"  - Because of Widget reasons.\n" +
		"    - The component statement.\n" +
		"    - Flow statement.\n\n" +
		"### APIs\n\n" +
		"- `spex run` (cli) — Runs.\n" +
		"  - usage\n" +
		"    ```sh\n    spex run\n    ```\n" +
		"  - options\n" +
		"    - --fast\n\n" +
		"### Architecture\n\n" +
		"#### Totally Different Title\n\n##### Responsibilities\n\n" +
		"- The component statement.\n" +
		"- Check Widget before Comp writes.\n" +
		"```json\n{\n  \"a\": 1\n}\n```\n" +
		"- Exit with exit 0.\n" + // a link to an exit code in a sentence reads as its label
		"\n###### Sub heading\n\n- Sub item.\n\n" +
		"### Data Flows\n\n" +
		"#### Flow\n\n##### Steps\n\n" +
		"- Emit Widget\n" +
		"  - The component statement.\n" +
		"  - Flow statement.\n\n"

	got := renderMigrated(t)
	if got != want {
		t.Fatalf("migrated render mismatch.\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

// no link syntax survives in the output.
func TestFR1_Units_NoLinkSyntaxSurvives(t *testing.T) {
	got := renderMigrated(t)
	if strings.Contains(got, "[[") || strings.Contains(got, "]]") {
		t.Fatalf("bracket syntax reached the reader:\n%s", got)
	}
	for _, id := range []string{"c00000000003", "e00000000001", "ccccccccccc1"} {
		if strings.Contains(got, id) {
			t.Errorf("id %s reached the reader:\n%s", id, got)
		}
	}
}

// the leaf's own heading is what lands at ####; the node's declared
// name appears as no heading.
func TestFR1_Units_LeafHeadingNotName(t *testing.T) {
	got := renderMigrated(t)
	if !strings.Contains(got, "#### Totally Different Title\n") {
		t.Errorf("leaf heading missing:\n%s", got)
	}
	if strings.Contains(got, "#### Comp\n") {
		t.Errorf("declared name rendered as a heading:\n%s", got)
	}
}

func TestFR1_Units_Deterministic(t *testing.T) {
	if renderMigrated(t) != renderMigrated(t) {
		t.Fatal("two renders of the same spec differ")
	}
}

// Project-owned units follow the project description.
func TestFR1_Units_ProjectOwnedUnits(t *testing.T) {
	dir := migratedSpec(t)
	writeFile(t, dir, "claims.json", `{"units": [
		{"id": "e00000000001", "name": "aaaaaaaaaaa1", "owner": "`+schema.IdentityHash("project", "p")+`", "text": "A project statement."}
	]}`)
	g, err := ReadSpec(dir)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := RenderMarkdown(g, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "# p\n\nProject desc.\n\n- A project statement.\n\n## Requirements") {
		t.Errorf("project unit not under the description:\n%s", buf.String())
	}
}

// A module without a units file renders exactly as before — links in an
// unmigrated leaf are inlined verbatim, no unit text appears.
func TestFR1_Units_UnmigratedLeafVerbatim(t *testing.T) {
	dir := migratedSpec(t)
	if err := os.Remove(filepath.Join(dir, "alpha", "claims.json")); err != nil {
		t.Fatal(err)
	}
	g, err := ReadSpec(dir)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := RenderMarkdown(g, &buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "- [[c00000000003|label]]\n") {
		t.Errorf("unmigrated leaf was rewritten:\n%s", got)
	}
	if strings.Contains(got, "  - usage") || strings.Contains(got, "A module-owned") {
		t.Errorf("unit text appeared with no units file:\n%s", got)
	}
}

// Requirement units are text of the owned statement and rationale; a listed
// unit of a trailing list renders as a nested item, not inside the sentence.
func TestFR1_Units_RationaleTrailingListNested(t *testing.T) {
	got := renderMigrated(t)
	want := "  - Because of Widget reasons.\n    - The component statement.\n    - Flow statement.\n"
	if !strings.Contains(got, want) {
		t.Errorf("trailing list not nested:\n%s", got)
	}
	if strings.Contains(got, "reasons. —") {
		t.Errorf("em dash survived in a sentence:\n%s", got)
	}
}

func TestFR1_Units_APISlotOrder(t *testing.T) {
	got := renderMigrated(t)
	if strings.Index(got, "  - usage") > strings.Index(got, "  - options") {
		t.Errorf("slots not in profile order (usage before options):\n%s", got)
	}
}

func TestFR1_ResolveLinks(t *testing.T) {
	g, err := ReadSpec(migratedSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	v := newUnitView(g)
	tests := []struct{ name, in, want string }{
		{"term label", "see [[c00000000005]].", "see Widget."},
		{"term with display", "see [[c00000000005|whatever]].", "see Widget."},
		{"exit code label", "[[e00000000001]]", "exit 0"},
		{"named node", "[[ccccccccccc1]] runs", "Comp runs"},
		{"module name", "[[111111111111]]", "alpha"},
		{"unknown with display", "[[ffffffffffff|shown]]", "shown"},
		{"unknown bare", "[[ffffffffffff]]", "ffffffffffff"},
		{"no links", "plain text", "plain text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.resolveLinks(tt.in); got != tt.want {
				t.Errorf("resolveLinks(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// The bundle opens with the node's own heading, expands the leaf, then lists
// the requirements it implements with the units they own.
func TestFR1_Bundle_Component(t *testing.T) {
	g, err := ReadSpec(migratedSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	b, ok := NewBundle(g, "alpha", "ccccccccccc1")
	if !ok {
		t.Fatal("NewBundle: node not found")
	}
	var buf bytes.Buffer
	if err := RenderBundle(b, &buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.HasPrefix(got, "# Totally Different Title\n") {
		t.Errorf("bundle must open with the leaf's own heading:\n%s", got)
	}
	for _, want := range []string{
		"- The component statement.\n",
		"- Check Widget before Comp writes.\n",
		"## Requirements\n\n- Req — A req\n  - The requirement statement.\n  - Because of Widget reasons.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("bundle missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "[[") || strings.HasPrefix(got, "# p\n") {
		t.Errorf("bracket syntax or project heading in bundle:\n%s", got)
	}
}

func TestFR1_Bundle_RequirementAndAPI(t *testing.T) {
	g, err := ReadSpec(migratedSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	b, ok := NewBundle(g, "alpha", "aabbccddeeff")
	if !ok {
		t.Fatal("requirement not found")
	}
	var buf bytes.Buffer
	if err := RenderBundle(b, &buf); err != nil {
		t.Fatal(err)
	}
	want := "# Req\n\n- Req — A req\n  - The requirement statement.\n  - Because of Widget reasons.\n" +
		"    - The component statement.\n    - Flow statement.\n\n"
	if buf.String() != want {
		t.Errorf("requirement bundle:\n got %q\nwant %q", buf.String(), want)
	}

	b, ok = NewBundle(g, "alpha", "a00000000001")
	if !ok {
		t.Fatal("api not found")
	}
	buf.Reset()
	if err := RenderBundle(b, &buf); err != nil {
		t.Fatal(err)
	}
	want = "# spex run\n\n- `spex run` (cli) — Runs.\n  - usage\n    ```sh\n    spex run\n    ```\n  - options\n    - --fast\n\n"
	if buf.String() != want {
		t.Errorf("api bundle:\n got %q\nwant %q", buf.String(), want)
	}

	if _, ok := NewBundle(g, "alpha", "nope"); ok {
		t.Error("NewBundle must report an unknown node")
	}
	if _, ok := NewBundle(g, "nomodule", "ccccccccccc1"); ok {
		t.Error("NewBundle must report an unknown module")
	}
}

// A bundle of a node in a module without a units file is the leaf as it
// stands: links and ` — ` tails stay verbatim, matching the whole-spec document.
func TestFR1_Units_UnmigratedBundleVerbatim(t *testing.T) {
	dir := migratedSpec(t)
	if err := os.Remove(filepath.Join(dir, "alpha", "claims.json")); err != nil {
		t.Fatal(err)
	}
	g, err := ReadSpec(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, ok := NewBundle(g, "alpha", "d00000000001")
	if !ok {
		t.Fatal("NewBundle: node not found")
	}
	var buf bytes.Buffer
	if err := RenderBundle(b, &buf); err != nil {
		t.Fatal(err)
	}
	want := "# Flow\n\n## Steps\n\n- Emit [[c00000000005]] — [[c00000000003]], [[c00000000009]]\n\n"
	if buf.String() != want {
		t.Errorf("unmigrated bundle:\n got %q\nwant %q", buf.String(), want)
	}
}

// A project-scoped node has a bundle too, assembled from the project's own
// declarations; a module's node is not one.
func TestFR1_Bundle_ProjectRequirement(t *testing.T) {
	g, err := ReadSpec(migratedSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(g.ProjectNodes) == 0 {
		t.Fatal("fixture has no project node")
	}
	id := g.ProjectNodes[0].ID
	b, ok := NewProjectBundle(g, id)
	if !ok {
		t.Fatalf("project node %s not found", id)
	}
	var buf bytes.Buffer
	if err := RenderBundle(b, &buf); err != nil {
		t.Fatal(err)
	}
	if want := "# " + g.ProjectNodes[0].Name + "\n\n- "; !strings.HasPrefix(buf.String(), want) {
		t.Errorf("project requirement bundle = %q, want prefix %q", buf.String(), want)
	}
	if _, ok := NewProjectBundle(g, "ccccccccccc1"); ok {
		t.Error("NewProjectBundle must not find a module's node")
	}
}
