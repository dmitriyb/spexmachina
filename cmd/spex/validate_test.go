package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dmitriyb/spexmachina/cli"
	"github.com/dmitriyb/spexmachina/internal/perf"
	"github.com/dmitriyb/spexmachina/schema"
	"github.com/dmitriyb/spexmachina/validator"
)

// runValidate executes `spex validate` with the given args and returns
// stdout, stderr, and the process exit code, mirroring main.go's exit-code
// and stderr handling — see diff_test.go's runDiff, which this follows.
func runValidate(t *testing.T, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	rootCmd := cli.NewRootCmd()
	rootCmd.AddCommand(newValidateCmd())

	errBuf := new(bytes.Buffer)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs(append([]string{"validate"}, args...))

	var execErr error
	stdout = captureStdout(t, func() {
		execErr = rootCmd.Execute()
	})

	if execErr != nil {
		fmt.Fprintln(errBuf, execErr)
		exitCode = 1
		var ec interface{ ExitCode() int }
		if errors.As(execErr, &ec) {
			exitCode = ec.ExitCode()
		}
	}
	return stdout, errBuf.String(), exitCode
}

// parseReport unmarshals a validate command's stdout into a ValidationReport,
// failing the test if the output is not valid JSON.
func parseReport(t *testing.T, out string) validator.ValidationReport {
	t.Helper()
	var report validator.ValidationReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	return report
}

// hasCheck reports whether the report carries at least one error from the
// named checker.
func hasCheck(report validator.ValidationReport, check string) bool {
	for _, e := range report.Errors {
		if e.Check == check {
			return true
		}
	}
	return false
}

func TestFR7_ValidateCommand_ValidSpec(t *testing.T) {
	specDir := setupTestSpec(t)

	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err != nil {
		t.Fatalf("want no error for valid spec, got %v", err)
	}

	var report validator.ValidationReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if !report.Valid {
		t.Fatalf("report should be valid, got errors: %v", report.Errors)
	}
	if report.ErrorCount != 0 {
		t.Fatalf("want 0 errors, got %d", report.ErrorCount)
	}
}

func TestFR7_ValidateCommand_InvalidSpec_Exit1(t *testing.T) {
	specDir := setupInvalidTestSpec(t)

	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for invalid spec, got nil")
	}

	var report validator.ValidationReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}
	if report.Valid {
		t.Fatal("report should not be valid for invalid spec")
	}
	if report.ErrorCount == 0 {
		t.Fatal("want at least 1 error for invalid spec")
	}
}

// TestFR7_ValidateCommand_ExitStatusMatchesReportValid pins that the exit
// status and the `valid` field of the JSON report are decided by one rule.
// Both derive from the ValidationReport that Report serializes, so a report
// with entries can never be printed alongside a zero exit status, nor an
// empty report alongside a non-zero one.
func TestFR7_ValidateCommand_ExitStatusMatchesReportValid(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*testing.T) string
	}{
		{"valid spec", setupTestSpec},
		{"invalid spec", setupInvalidTestSpec},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runSpex(t, "validate", "--spec-dir", tt.setup(t))

			var report validator.ValidationReport
			if jsonErr := json.Unmarshal([]byte(out), &report); jsonErr != nil {
				t.Fatalf("output should be valid JSON: %v\noutput: %s", jsonErr, out)
			}

			if report.Valid != (err == nil) {
				t.Fatalf("report.valid=%v but exit error=%v; the two must agree", report.Valid, err)
			}
			if report.Valid != (report.ErrorCount == 0) {
				t.Fatalf("report.valid=%v but error_count=%d", report.Valid, report.ErrorCount)
			}
			if report.WarningCount != 0 {
				t.Fatalf("want warning_count=0, got %d", report.WarningCount)
			}
		})
	}
}

// V12: a non-existent --spec-dir exits 1 with an error indicating
// project.json was not found, and the output is still valid JSON.
func TestFR7_ValidateCommand_NonexistentDir(t *testing.T) {
	out, err := runSpex(t, "validate", "--spec-dir", "/nonexistent/spec/dir")
	if err == nil {
		t.Fatal("want error for nonexistent dir, got nil")
	}

	report := parseReport(t, out) // must still be valid JSON, not a panic trace
	if report.Valid {
		t.Fatal("want valid=false")
	}
	if !hasCheck(report, "schema") {
		t.Fatalf("want a schema check error, got: %v", report.Errors)
	}

	var found bool
	for _, e := range report.Errors {
		if strings.Contains(e.Message, "project.json") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("want an error message indicating project.json was not found, got: %v", report.Errors)
	}
}

func TestFR7_ValidateCommand_AggregatesAllCheckers(t *testing.T) {
	specDir := setupInvalidTestSpec(t)

	out, _ := runSpex(t, "validate", "--spec-dir", specDir)

	var report validator.ValidationReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output should be valid JSON: %v\noutput: %s", err, out)
	}

	checks := map[string]bool{}
	for _, e := range report.Errors {
		checks[e.Check] = true
	}
	if len(checks) == 0 {
		t.Fatal("want errors from at least one checker")
	}
}

func TestFR7_ValidateCommand_StructuredJSON(t *testing.T) {
	specDir := setupTestSpec(t)

	out, _ := runSpex(t, "validate", "--spec-dir", specDir)

	var report validator.ValidationReport
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("output should be valid JSON report: %v\noutput: %s", err, out)
	}

	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatalf("output should be valid JSON: %v", err)
	}
	for _, field := range []string{"valid", "error_count", "warning_count", "errors"} {
		if _, ok := raw[field]; !ok {
			t.Fatalf("report missing field %q", field)
		}
	}
}

func TestFR7_ValidateCommand_DefaultDir(t *testing.T) {
	t.Chdir(t.TempDir())
	_, err := runSpex(t, "validate")
	if err == nil {
		t.Fatal("want error when default spec/ missing, got nil")
	}
}

// V10: a valid spec at the default spec/ directory validates and exits 0
// when no --spec-dir is given.
func TestFR7_ValidateCommand_DefaultDirValidSpec(t *testing.T) {
	tmp := t.TempDir()
	specDir := filepath.Join(tmp, "spec")
	if err := os.MkdirAll(specDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeValidSpecFiles(t, specDir)

	t.Chdir(tmp)
	out, err := runSpex(t, "validate")
	if err != nil {
		t.Fatalf("want no error for valid default spec/, got %v\noutput: %s", err, out)
	}
	report := parseReport(t, out)
	if !report.Valid {
		t.Fatalf("want valid=true, got errors: %v", report.Errors)
	}
}

// V13: the validator can validate spex-machina's own spec directory.
func TestFR7_ValidateCommand_SelfValidate(t *testing.T) {
	specDir := filepath.Join("..", "..", "spec")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err != nil {
		t.Fatalf("want no error self-validating spec/, got %v\noutput: %s", err, out)
	}
	report := parseReport(t, out)
	if !report.Valid {
		t.Fatalf("want valid=true self-validating own spec, got errors: %v", report.Errors)
	}
}

// V14: stdout is piped, non-TTY output, so JSON is compact — single line,
// no indentation.
func TestFR7_ValidateCommand_PipedOutputIsCompact(t *testing.T) {
	specDir := setupTestSpec(t)

	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err != nil {
		t.Fatalf("want no error for valid spec, got %v", err)
	}

	if strings.Contains(out, "\n  ") {
		t.Errorf("want compact JSON with no indentation, got: %s", out)
	}
	if n := strings.Count(strings.TrimRight(out, "\n"), "\n"); n != 0 {
		t.Errorf("want a single line of JSON, got %d embedded newlines: %s", n, out)
	}
}

// V2: a schema violation in project.json exits 1 with a "schema" check error.
func TestFR7_ValidateCommand_SchemaErrorExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "missing_name")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for schema violation, got nil")
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatal("want valid=false")
	}
	if !hasCheck(report, "schema") {
		t.Fatalf("want a schema check error, got: %v", report.Errors)
	}
}

// V3: a component referencing a content file that does not exist exits 1
// with a "content" check error.
func TestFR7_ValidateCommand_ContentErrorExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "content_missing")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for missing content file, got nil")
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatal("want valid=false")
	}
	if !hasCheck(report, "content") {
		t.Fatalf("want a content check error, got: %v", report.Errors)
	}
}

// V4: a module dependency cycle exits 1 with a "dag" check error.
func TestFR7_ValidateCommand_DAGCycleExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "dag_module_cycle")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for DAG cycle, got nil")
	}
	report := parseReport(t, out)
	if !hasCheck(report, "dag") {
		t.Fatalf("want a dag check error, got: %v", report.Errors)
	}
}

// V6: a duplicate identity hash exits 1 with an "id" check error.
func TestFR7_ValidateCommand_IDDuplicationExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "id_dup")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for duplicate ID, got nil")
	}
	report := parseReport(t, out)
	if !hasCheck(report, "id") {
		t.Fatalf("want an id check error, got: %v", report.Errors)
	}
}

// V7: a module name mismatch exits 1 with a "name_consistency" check error.
func TestFR7_ValidateCommand_NameMismatchExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "name_case_mismatch")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for name mismatch, got nil")
	}
	report := parseReport(t, out)
	if !hasCheck(report, "name_consistency") {
		t.Fatalf("want a name_consistency check error, got: %v", report.Errors)
	}
}

// V15: an uncovered component exits 1 with a "test_coverage" check error.
func TestFR7_ValidateCommand_TestCoverageErrorExit1(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "coverage_one_uncovered")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for uncovered component, got nil")
	}
	report := parseReport(t, out)
	if !hasCheck(report, "test_coverage") {
		t.Fatalf("want a test_coverage check error, got: %v", report.Errors)
	}
}

// V8: a spec with a schema error, a content error and a DAG cycle at once
// reports errors from all three checkers in a single run — no checker
// short-circuits the sequence.
func TestFR7_ValidateCommand_MultipleCheckerErrorsAllReported(t *testing.T) {
	dir := t.TempDir()
	comp1Hash := schema.IdentityHash("alpha", "component", "Comp1")

	// project.json omits the required "name" field (schema error) and
	// declares two modules with a circular requires_module (dag error).
	writeTestFile(t, dir, "project.json", `{
		"modules": [
			{"id": "aaaaaaaaaaaa", "name": "alpha", "path": "alpha", "requires_module": ["bbbbbbbbbbbb"]},
			{"id": "bbbbbbbbbbbb", "name": "beta", "path": "beta", "requires_module": ["aaaaaaaaaaaa"]}
		]
	}`)

	alphaDir := filepath.Join(dir, "alpha")
	if err := os.MkdirAll(alphaDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Comp1's content file does not exist (content error).
	writeTestFile(t, alphaDir, "module.json", `{
		"name": "alpha",
		"components": [
			{"id": "`+comp1Hash+`", "name": "Comp1", "content": "missing.md"}
		]
	}`)

	betaDir := filepath.Join(dir, "beta")
	if err := os.MkdirAll(betaDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, betaDir, "module.json", `{"name": "beta"}`)

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error, got nil")
	}
	report := parseReport(t, out)

	checks := map[string]bool{}
	for _, e := range report.Errors {
		checks[e.Check] = true
	}
	for _, want := range []string{"schema", "content", "dag"} {
		if !checks[want] {
			t.Errorf("want an error from checker %q, got checks: %v", want, checks)
		}
	}
}

// V9: checkers run in the fixed order and none short-circuits — a module.json
// that fails to parse produces one error per checker, all ten at that path.
// The final report is sorted by path only, so ties come back in whatever
// order the sort produced; assert the set of checks at that path, not their
// sequence.
func TestFR7_ValidateCommand_ChecksRunInFixedOrder(t *testing.T) {
	specDir := filepath.Join("..", "..", "validator", "testdata", "name_invalid_json")
	out, err := runSpex(t, "validate", "--spec-dir", specDir)
	if err == nil {
		t.Fatal("want error for unparseable module.json, got nil")
	}
	report := parseReport(t, out)

	wantChecks := []string{
		"schema", "content", "link", "id", "id_derivation",
		"dag", "name_consistency", "test_coverage", "requirement_coverage", "coupled_section",
	}
	if len(report.Errors) != len(wantChecks) {
		t.Fatalf("want %d entries (one per checker), got %d: %v", len(wantChecks), len(report.Errors), report.Errors)
	}
	gotChecks := map[string]bool{}
	for _, e := range report.Errors {
		if e.Path != "alpha/module.json" {
			t.Errorf("want path=alpha/module.json, got %q", e.Path)
		}
		gotChecks[e.Check] = true
	}
	for _, c := range wantChecks {
		if !gotChecks[c] {
			t.Errorf("missing entry from checker %q", c)
		}
	}
}

// S17: a malformed spec/profile.json is a single early refusal, resolved
// once ahead of any check — never a per-check cascade of schema-conformance
// errors once each checker resolves the profile for itself. Mirrors
// diff_test.go's TestFR4_E2b_DiffCommand_MalformedProfile.
func TestFR7_S17_ValidateCommand_MalformedProfile(t *testing.T) {
	specDir := setupTestSpec(t)

	profilePath := filepath.Join(specDir, "profile.json")
	writeTestFile(t, specDir, "profile.json", "{not valid json")

	out, stderr, exitCode := runValidate(t, "--spec-dir", specDir)
	if exitCode != 1 {
		t.Fatalf("want exit 1 for a malformed profile, got %d\nstderr: %s", exitCode, stderr)
	}
	if out != "" {
		t.Fatalf("no validation report should print once the profile fails to resolve, got stdout: %s", out)
	}
	if !strings.Contains(stderr, profilePath) {
		t.Fatalf("stderr should name the profile file %q, got: %s", profilePath, stderr)
	}
	if !strings.Contains(stderr, "validate: schema: resolve profile") {
		t.Fatalf("stderr should be the profile resolution's own single early error, got: %s", stderr)
	}
}

// V16: a project requirement declaring derivation "pending" that nothing
// derives is reported as a disclosure note, not an error — the run still
// exits 0. Removing the derivation field from the same fixture flips the run
// to exit 1 with a requirement_coverage error, proving the field (and only
// the field) downgrades the finding.
func TestFR7_ValidateCommand_PendingDerivationIsNoteNotError(t *testing.T) {
	buildSpec := func(t *testing.T, pending bool) string {
		t.Helper()
		dir := t.TempDir()

		derivation := ""
		if pending {
			derivation = `, "derivation": "pending"`
		}
		writeTestFile(t, dir, "project.json", `{
			"name": "test-project",
			"modules": [
				{"id": "000000000001", "name": "alpha", "path": "alpha"}
			],
			"requirements": [
				{"id": "aaaaaaaaaaaa", "name": "Feature A", "type": "functional", "priority": 1},
				{"id": "bbbbbbbbbbbb", "name": "Feature B", "type": "functional", "priority": 2`+derivation+`}
			]
		}`)

		alphaDir := filepath.Join(dir, "alpha")
		if err := os.MkdirAll(alphaDir, 0755); err != nil {
			t.Fatal(err)
		}
		modReqHash := schema.IdentityHash("alpha", "requirement", "Mod Feat A")
		compHash := schema.IdentityHash("alpha", "component", "Comp1")
		testHash := schema.IdentityHash("alpha", "test_section", "Comp1 tests")
		writeTestFile(t, alphaDir, "module.json", `{
			"name": "alpha",
			"requirements": [
				{"id": "`+modReqHash+`", "preq_id": "aaaaaaaaaaaa", "name": "Mod Feat A", "type": "functional"}
			],
			"components": [
				{"id": "`+compHash+`", "name": "Comp1", "content": "arch_comp1.md", "implements": ["`+modReqHash+`"]}
			],
			"test_sections": [
				{"id": "`+testHash+`", "name": "Comp1 tests", "content": "test_comp1.md", "describes": ["`+compHash+`"]}
			]
		}`)
		writeTestFile(t, alphaDir, "arch_comp1.md", "# Comp1 architecture\n")
		writeTestFile(t, alphaDir, "test_comp1.md", "# Comp1 tests\n")

		return dir
	}

	t.Run("pending derivation is a note, exit 0", func(t *testing.T) {
		out, err := runSpex(t, "validate", "--spec-dir", buildSpec(t, true))
		if err != nil {
			t.Fatalf("want no error, got %v\noutput: %s", err, out)
		}
		report := parseReport(t, out)
		if !report.Valid {
			t.Fatalf("want valid=true, got errors: %v", report.Errors)
		}
		if report.ErrorCount != 0 {
			t.Fatalf("want error_count=0, got %d", report.ErrorCount)
		}
		if report.WarningCount != 0 {
			t.Fatalf("want warning_count=0, got %d", report.WarningCount)
		}
		if len(report.Notes) != 1 {
			t.Fatalf("want exactly 1 note, got %d: %v", len(report.Notes), report.Notes)
		}
		if report.Notes[0].Type != "pending_derivation" {
			t.Fatalf("want note type=pending_derivation, got %q", report.Notes[0].Type)
		}
		if len(report.Notes[0].Related) != 1 || report.Notes[0].Related[0] != "bbbbbbbbbbbb" {
			t.Fatalf("want note naming requirement bbbbbbbbbbbb, got %v", report.Notes[0].Related)
		}
	})

	t.Run("without derivation field, same gap is an error, exit 1", func(t *testing.T) {
		out, err := runSpex(t, "validate", "--spec-dir", buildSpec(t, false))
		if err == nil {
			t.Fatal("want error, got nil")
		}
		report := parseReport(t, out)
		if report.Valid {
			t.Fatal("want valid=false")
		}
		if !hasCheck(report, "requirement_coverage") {
			t.Fatalf("want a requirement_coverage check error, got: %v", report.Errors)
		}
		if len(report.Notes) != 0 {
			t.Fatalf("want no notes once the gap is an error, got: %v", report.Notes)
		}
	})
}

// E1: an empty directory with no project.json exits 1 with a structured
// error rather than a panic.
func TestFR7_ValidateCommand_EmptyDirNoProjectJSON(t *testing.T) {
	dir := t.TempDir()

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for missing project.json, got nil")
	}
	_ = parseReport(t, out) // must still be valid JSON, not a panic trace
}

// E2: project.json with zero modules exits 1 with a schema check error:
// schema/project.schema.json puts minItems:1 on modules, so SchemaChecker
// rejects the file before any structural check runs. Structural validation
// alone would pass — no nodes to check — so the schema is the only checker
// with something to say, and the test asserts nothing else reports.
func TestFR7_ValidateCommand_ZeroModules(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "project.json", `{"name": "empty-project", "modules": []}`)

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for zero modules under the current schema's minItems:1, got nil")
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatal("want valid=false")
	}
	if !hasCheck(report, "schema") {
		t.Fatalf("zero modules should be rejected by the schema check, got: %v", report.Errors)
	}
	for _, e := range report.Errors {
		if e.Check != "schema" {
			t.Errorf("want only schema errors for a zero-module project, got %s at %s: %s", e.Check, e.Path, e.Message)
		}
	}
}

// E4: a spec producing 500 validation errors reports all 500, with no
// truncation.
func TestFR7_ValidateCommand_LargeErrorCount(t *testing.T) {
	const n = 500
	dir := t.TempDir()

	// A filler module that derives none of the requirements below, so the
	// schema's modules minItems:1 is satisfied without covering anything.
	var sb strings.Builder
	sb.WriteString(`{"name": "large-error-count", "modules": [{"id": "aaaaaaaaaaaa", "name": "filler", "path": "filler"}], "requirements": [`)
	for i := 1; i <= n; i++ {
		if i > 1 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"id": "%012x", "name": "Req %d", "type": "functional", "priority": 1}`, i, i)
	}
	sb.WriteString(`]}`)
	writeTestFile(t, dir, "project.json", sb.String())

	fillerDir := filepath.Join(dir, "filler")
	if err := os.MkdirAll(fillerDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, fillerDir, "module.json", `{"name": "filler"}`)

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for uncovered requirements, got nil")
	}
	report := parseReport(t, out)
	if report.ErrorCount != n {
		t.Fatalf("want error_count=%d, got %d", n, report.ErrorCount)
	}
	if len(report.Errors) != n {
		t.Fatalf("want %d entries in errors array, got %d", n, len(report.Errors))
	}
}

// E5: a relative --spec-dir is resolved to an absolute path before checkers
// run, but the paths in the report stay relative to the spec directory, not
// absolute filesystem paths.
func TestFR7_ValidateCommand_RelativePathResolution(t *testing.T) {
	base := t.TempDir()
	specDir := filepath.Join(base, "myspec")
	if err := os.MkdirAll(specDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, specDir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"}
		]
	}`)
	alphaDir := filepath.Join(specDir, "alpha")
	if err := os.MkdirAll(alphaDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, alphaDir, "module.json", `{
		"name": "alpha",
		"components": [
			{"id": "aabbccddeeff", "name": "Comp1", "content": "arch_comp1.md"}
		]
	}`)

	t.Chdir(base)
	out, err := runSpex(t, "validate", "--spec-dir", "./myspec")
	if err == nil {
		t.Fatal("want error for missing content file, got nil")
	}
	report := parseReport(t, out)
	if len(report.Errors) == 0 {
		t.Fatal("want at least one error")
	}
	for _, e := range report.Errors {
		if strings.HasPrefix(e.Path, "/") || strings.HasPrefix(e.Path, base) {
			t.Errorf("want a path relative to the spec dir, got absolute-looking path %q", e.Path)
		}
	}
}

// E6: a checker's error message containing a quote character still
// serializes as valid, correctly-escaped JSON.
func TestFR7_ValidateCommand_SpecialCharactersInMessage(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, dir, "project.json", `{
		"name": "quote-test",
		"modules": [
			{"id": "000000000001", "name": "it's", "path": "alpha"}
		]
	}`)
	alphaDir := filepath.Join(dir, "alpha")
	if err := os.MkdirAll(alphaDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, alphaDir, "module.json", `{"name": "IT'S"}`)

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want error for name mismatch, got nil")
	}
	report := parseReport(t, out)

	found := false
	for _, e := range report.Errors {
		if e.Check == "name_consistency" && strings.Contains(e.Message, "'") {
			found = true
		}
	}
	if !found {
		t.Fatalf("want a name_consistency error mentioning the quoted name, got: %v", report.Errors)
	}
}

// E7: a spec with 100 modules, 10 requirements, 5 components and 5
// test_sections per module (2000 module-scoped nodes plus the 100 module
// declarations) validates in under a second, per requirement b42c5cdf874b
// (fast validation).
func TestFR7_ValidateCommand_PerformanceBudget(t *testing.T) {
	dir := buildLargeValidSpec(t, 100, 10, 5, 5)

	var (
		out string
		err error
	)
	perf.Within(t, time.Second, func() {
		out, err = runSpex(t, "validate", "--spec-dir", dir)
	})

	if err != nil {
		t.Fatalf("want no error for a valid large spec, got %v\noutput: %s", err, out)
	}
	report := parseReport(t, out)
	if !report.Valid {
		t.Fatalf("want valid=true, got errors: %v", report.Errors)
	}
}

// buildLargeValidSpec writes a fully valid spec with the given number of
// modules, each carrying reqsPerModule requirements, compsPerModule
// components (each implementing two requirements) and testsPerModule test
// sections (each describing one component). compsPerModule*2 must equal
// reqsPerModule, and testsPerModule must equal compsPerModule, so every
// requirement is implemented and every component is covered.
func buildLargeValidSpec(t *testing.T, modules, reqsPerModule, compsPerModule, testsPerModule int) string {
	t.Helper()
	dir := t.TempDir()

	proj := schema.Project{Name: "large-project"}
	for m := 0; m < modules; m++ {
		modName := fmt.Sprintf("module%d", m)
		modID := fmt.Sprintf("%012x", m+1)
		preqID := fmt.Sprintf("%012x", 0x100000+m)
		priority := 1

		proj.Modules = append(proj.Modules, schema.Module{ID: modID, Name: modName, Path: modName})
		proj.Requirements = append(proj.Requirements, schema.Requirement{
			ID:       preqID,
			Type:     "functional",
			Title:    fmt.Sprintf("Project requirement %d", m),
			Priority: &priority,
		})

		modDir := filepath.Join(dir, modName)
		if err := os.MkdirAll(modDir, 0755); err != nil {
			t.Fatal(err)
		}

		modSpec := schema.ModuleSpec{Name: modName}
		reqIDs := make([]string, reqsPerModule)
		for r := 0; r < reqsPerModule; r++ {
			title := fmt.Sprintf("Req%d", r)
			id := schema.IdentityHash(modName, "requirement", title)
			reqIDs[r] = id
			modSpec.Requirements = append(modSpec.Requirements, schema.ModuleRequirement{
				ID:     id,
				PreqID: preqID,
				Type:   "functional",
				Title:  title,
			})
		}

		reqsPerComp := reqsPerModule / compsPerModule
		compIDs := make([]string, compsPerModule)
		for c := 0; c < compsPerModule; c++ {
			name := fmt.Sprintf("Comp%d", c)
			id := schema.IdentityHash(modName, "component", name)
			compIDs[c] = id
			content := fmt.Sprintf("arch_comp%d.md", c)
			modSpec.Components = append(modSpec.Components, schema.Component{
				ID:         id,
				Name:       name,
				Content:    content,
				Implements: reqIDs[c*reqsPerComp : (c+1)*reqsPerComp],
			})
			writeTestFile(t, modDir, content, fmt.Sprintf("# %s architecture\n", name))
		}

		compsPerTest := compsPerModule / testsPerModule
		for ts := 0; ts < testsPerModule; ts++ {
			name := fmt.Sprintf("Test%d", ts)
			id := schema.IdentityHash(modName, "test_section", name)
			content := fmt.Sprintf("test_comp%d.md", ts)
			modSpec.TestSections = append(modSpec.TestSections, schema.TestSection{
				ID:        id,
				Name:      name,
				Content:   content,
				Describes: compIDs[ts*compsPerTest : (ts+1)*compsPerTest],
			})
			writeTestFile(t, modDir, content, fmt.Sprintf("# %s tests\n", name))
		}

		modBytes, err := json.Marshal(modSpec)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, modDir, "module.json", string(modBytes))
	}

	projBytes, err := json.Marshal(proj)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "project.json", string(projBytes))

	return dir
}

// setupInvalidTestSpec creates a spec with a missing content file.
func setupInvalidTestSpec(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"}
		]
	}`)

	alphaDir := dir + "/alpha"
	if err := makeDir(alphaDir); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, alphaDir, "module.json", `{
		"name": "alpha",
		"components": [
			{"id": "aabbccddeeff", "name": "Comp1", "content": "arch_comp1.md"}
		]
	}`)

	return dir
}

func makeDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// TestFR7_V17_ValidateCommand_CoupledSectionErrorsExit1 drives the
// coupled-section checker through spex validate: a coupled section whose
// name matches no module, and a second section duplicating that name,
// each yield a coupled_section error located by array index; with the
// module present, its section.schema.json in place, a body valid against
// it and the duplicate removed, the same spec validates clean.
func TestFR7_V17_ValidateCommand_CoupledSectionErrorsExit1(t *testing.T) {
	dir := t.TempDir()
	writeValidSpecFiles(t, dir)
	sectionSchema := `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["versioning"],"properties":{"versioning":{"type":"object","required":["scheme"],"properties":{"scheme":{"type":"string"}}}},"additionalProperties":false}`

	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"}
		],
		"sections": [
			{"id": "000000000001", "name": "delivery", "type": "coupled", "versioning": {"scheme": "semver"}},
			{"id": "000000000002", "name": "delivery", "type": "informational"}
		]
	}`)
	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want exit 1 for coupled-section errors, got nil")
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatalf("want valid:false, got report %+v", report)
	}
	var absentModule, duplicateName bool
	for _, e := range report.Errors {
		if e.Check != "coupled_section" {
			t.Fatalf("only coupled_section errors expected on this spec, got %s at %s: %s", e.Check, e.Path, e.Message)
		}
		switch e.Path {
		case "project.json:/sections/0":
			if strings.Contains(e.Message, "delivery") && strings.Contains(strings.ToLower(e.Message), "module") {
				absentModule = true
			}
		case "project.json:/sections/1":
			if strings.Contains(e.Message, "duplicate section name") {
				duplicateName = true
			}
		default:
			t.Fatalf("coupled_section error should be located by sections index, got path %q", e.Path)
		}
	}
	if !absentModule || !duplicateName {
		t.Fatalf("want an absent-module error at sections/0 and a duplicate-name error at sections/1, got: %v", report.Errors)
	}

	// The positive arm: module present, schema in place, body valid, duplicate gone.
	deliveryDir := filepath.Join(dir, "delivery")
	if err := os.MkdirAll(deliveryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, deliveryDir, "module.json", `{"name": "delivery"}`)
	writeTestFile(t, deliveryDir, "section.schema.json", sectionSchema)
	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"},
			{"id": "000000000002", "name": "delivery", "path": "delivery"}
		],
		"sections": [
			{"id": "000000000001", "name": "delivery", "type": "coupled", "versioning": {"scheme": "semver"}}
		]
	}`)
	out, err = runSpex(t, "validate", "--spec-dir", dir)
	if err != nil {
		t.Fatalf("want exit 0 once the coupled section is satisfied, got %v\n%s", err, out)
	}
	if hasCheck(parseReport(t, out), "coupled_section") {
		t.Fatalf("want no coupled_section error after the fix, got: %s", out)
	}
}

// TestFR7_V18_ValidateCommand_UnimplementedModuleRequirementExit1 drives
// the requirement-coverage checker's module half through spex validate: a
// module requirement no component implements is a requirement_coverage
// error naming it; once a component implements it the spec validates clean.
func TestFR7_V18_ValidateCommand_UnimplementedModuleRequirementExit1(t *testing.T) {
	dir := t.TempDir()
	writeValidSpecFiles(t, dir)
	writeTestFile(t, dir, "project.json", `{
		"name": "test-project",
		"requirements": [
			{"id": "000000000001", "name": "Project feature", "type": "functional", "priority": 1}
		],
		"modules": [
			{"id": "000000000001", "name": "alpha", "path": "alpha"}
		]
	}`)
	comp1Hash := schema.IdentityHash("alpha", "component", "Comp1")
	test1Hash := schema.IdentityHash("alpha", "test_section", "Comp1 tests")
	reqHash := schema.IdentityHash("alpha", "requirement", "Mod Feat B")
	alphaMod := func(implements string) string {
		return `{
		"name": "alpha",
		"requirements": [
			{"id": "` + reqHash + `", "name": "Mod Feat B", "type": "functional", "preq_id": "000000000001"}
		],
		"components": [
			{"id": "` + comp1Hash + `", "name": "Comp1", "content": "arch_comp1.md"` + implements + `}
		],
		"test_sections": [
			{"id": "` + test1Hash + `", "name": "Comp1 tests", "content": "test_comp1.md", "describes": ["` + comp1Hash + `"]}
		]
	}`
	}
	writeTestFile(t, filepath.Join(dir, "alpha"), "module.json", alphaMod(""))
	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatal("want exit 1 for an unimplemented module requirement, got nil")
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatalf("want valid:false, got %+v", report)
	}
	found := 0
	for _, e := range report.Errors {
		if e.Check != "requirement_coverage" {
			t.Fatalf("only a requirement_coverage error expected on this spec, got %s at %s: %s", e.Check, e.Path, e.Message)
		}
		if strings.Contains(e.Message, reqHash) && strings.Contains(e.Message, "Mod Feat B") {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("want exactly one requirement_coverage error naming %s \"Mod Feat B\", got: %v", reqHash, report.Errors)
	}

	writeTestFile(t, filepath.Join(dir, "alpha"), "module.json", alphaMod(`, "implements": ["`+reqHash+`"]`))
	out, err = runSpex(t, "validate", "--spec-dir", dir)
	if err != nil {
		t.Fatalf("want exit 0 once Comp1 implements the requirement, got %v\n%s", err, out)
	}
	if hasCheck(parseReport(t, out), "requirement_coverage") {
		t.Fatalf("want no requirement_coverage error after the fix, got: %s", out)
	}
}

// copyFormatBaseline copies validator/testdata/format_baseline — a migrated
// (spec_version 2) pair of modules whose units files conform — into a temp
// directory the test may then edit.
func copyFormatBaseline(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "validator", "testdata", "format_baseline")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy baseline: %v", err)
	}
	return dst
}

// V9 (format): the eleventh check runs after the ten others and contributes
// to the same report. adapters/module.json will not parse, so each of the ten
// earlier checkers reports there; lifecycle's unit has an owner that does not
// exist, so format reports too. One run must carry all eleven checks — format
// is not short-circuited by the earlier failures.
func TestFR7_V9_ValidateCommand_FormatCheckRuns(t *testing.T) {
	dir := copyFormatBaseline(t)
	claims := filepath.Join(dir, "lifecycle", "claims.json")
	data, err := os.ReadFile(claims)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(data), `"owner": "489d5cf6d42e"`, `"owner": "ffffffffffff"`, 1)
	if broken == string(data) {
		t.Fatal("fixture edit did not apply")
	}
	if err := os.WriteFile(claims, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "adapters", "module.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runSpex(t, "validate", "--spec-dir", dir)
	if err == nil {
		t.Fatalf("want exit 1, got nil\noutput: %s", out)
	}
	report := parseReport(t, out)
	if report.Valid {
		t.Fatal("want valid=false")
	}

	got := map[string]bool{}
	for _, e := range report.Errors {
		got[e.Check] = true
	}
	wantChecks := []string{
		"schema", "content", "link", "id", "id_derivation",
		"dag", "name_consistency", "test_coverage", "requirement_coverage", "coupled_section",
		"format",
	}
	for _, c := range wantChecks {
		if !got[c] {
			t.Errorf("missing entry from checker %q; got checks %v\nerrors: %v", c, got, report.Errors)
		}
	}

	// The aggregated report is sorted by path, so entries from different
	// checkers interleave by location rather than grouping by checker.
	for i := 1; i < len(report.Errors); i++ {
		if report.Errors[i-1].Path > report.Errors[i].Path {
			t.Errorf("report not sorted by path: %q before %q", report.Errors[i-1].Path, report.Errors[i].Path)
		}
	}
}

// V19: a migrated module is held by the format check, and its near-duplicate
// report moves no exit code.
func TestFR7_V19_ValidateCommand_MigratedModuleHeldByFormat(t *testing.T) {
	dir := copyFormatBaseline(t)

	t.Run("conforming units: exit 0 with near-duplicate notes", func(t *testing.T) {
		out, err := runSpex(t, "validate", "--spec-dir", dir)
		if err != nil {
			t.Fatalf("want exit 0, got %v\noutput: %s", err, out)
		}
		report := parseReport(t, out)
		if !report.Valid || report.ErrorCount != 0 {
			t.Fatalf("want valid with no errors, got: %+v", report.Errors)
		}
		var pair, count bool
		for _, n := range report.Notes {
			switch n.Type {
			case "near_duplicate":
				pair = true
			case "near_duplicate_count":
				count = strings.Contains(n.Message, "lifecycle")
			}
		}
		if !pair || !count {
			t.Fatalf("want a near_duplicate pair note and a lifecycle count note, got: %+v", report.Notes)
		}
	})

	t.Run("dropped unit item: exit 1 with an order entry, notes alongside", func(t *testing.T) {
		leaf := filepath.Join(dir, "lifecycle", "arch_journal.md")
		data, err := os.ReadFile(leaf)
		if err != nil {
			t.Fatal(err)
		}
		edited := strings.Replace(string(data), "- [[f60000000004]]\n", "", 1)
		if edited == string(data) {
			t.Fatal("fixture edit did not apply")
		}
		if err := os.WriteFile(leaf, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runSpex(t, "validate", "--spec-dir", dir)
		if err == nil {
			t.Fatalf("want exit 1\noutput: %s", out)
		}
		report := parseReport(t, out)
		if report.Valid || report.ErrorCount != 1 || len(report.Errors) != 1 {
			t.Fatalf("want exactly one error, got: %+v", report.Errors)
		}
		e := report.Errors[0]
		// V19 words the location as the leaf; the checker locates the finding at
		// the unlisted unit and names the leaf in the message (drift
		// spexmachina-ooeu.23). Assert the shipped path.
		if e.Check != "format" || e.Path != "lifecycle/claims.json:/units/f60000000004" || !strings.Contains(e.Message, "lifecycle/arch_journal.md") {
			t.Fatalf("want format at the unlisted unit, naming lifecycle/arch_journal.md, got %+v", e)
		}
		if first, _, _ := strings.Cut(e.Message, " "); first != "order" {
			t.Fatalf("want message opening with order, got %q", e.Message)
		}
		if !strings.Contains(e.Message, "f60000000004") || !strings.Contains(e.Message, "fix: ") {
			t.Fatalf("want message naming the unlisted unit and a fix, got %q", e.Message)
		}
		if len(report.Notes) == 0 {
			t.Fatal("want the near-duplicate notes beside the error")
		}
	})
}

// S19 (conformance and content tests): units files are held by the composed
// units schema, asserted through `spex validate`. The baseline gains a module
// without a units file; each copy breaks one unit's shape, and restoring the
// field returns the run to exit 0.
func TestFR7_S19_ValidateCommand_UnitsFilesHeldByComposedSchema(t *testing.T) {
	const bare = "bare"

	// readUnits/writeUnits round-trip a units file through generic maps so a
	// field can be set to a value of the wrong type.
	readUnits := func(t *testing.T, path string) (map[string]any, []any) {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		units, ok := doc["units"].([]any)
		if !ok {
			t.Fatalf("%s: no units array", path)
		}
		return doc, units
	}
	writeUnits := func(t *testing.T, path string, doc map[string]any) {
		t.Helper()
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// newSpec copies the baseline and adds the module that carries no units
	// file.
	newSpec := func(t *testing.T) string {
		t.Helper()
		dir := copyFormatBaseline(t)
		pj := filepath.Join(dir, "project.json")
		data, err := os.ReadFile(pj)
		if err != nil {
			t.Fatal(err)
		}
		edited := strings.Replace(string(data),
			`"requires_module": ["f10000000001"]}`,
			`"requires_module": ["f10000000001"]},
    {"id": "f10000000009", "name": "`+bare+`", "path": "`+bare+`", "description": "A module with no units file."}`, 1)
		if edited == string(data) {
			t.Fatal("fixture edit did not apply")
		}
		if err := os.WriteFile(pj, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, bare), 0o755); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(dir, bare), "module.json", `{"name": "`+bare+`", "description": "A module with no units file."}`)
		return dir
	}

	dir := newSpec(t)
	if out, err := runSpex(t, "validate", "--spec-dir", dir); err != nil {
		t.Fatalf("fixture: want exit 0, got %v\noutput: %s", err, out)
	}

	tests := []struct {
		name     string
		file     string // units file, relative to the spec dir
		id       string
		field    string
		broken   any
		restored any
		wantPath string
	}{
		{"module unit kind remark", "lifecycle/claims.json", "f60000000001", "kind", "remark", nil, "lifecycle/claims.json:/units/0/kind"},
		{"term retired a string", "lifecycle/claims.json", "f60000000006", "retired", "settled", []any{"settled"}, "lifecycle/claims.json:/units/6/retired"},
		{"project exit code value a string", "claims.json", "f20000000001", "value", "zero", float64(0), "claims.json:/units/0/value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := newSpec(t)
			path := filepath.Join(dir, tt.file)
			doc, units := readUnits(t, path)
			var unit map[string]any
			for _, u := range units {
				if m := u.(map[string]any); m["id"] == tt.id {
					unit = m
				}
			}
			if unit == nil {
				t.Fatalf("unit %s not in %s", tt.id, tt.file)
			}

			unit[tt.field] = tt.broken
			writeUnits(t, path, doc)
			out, err := runSpex(t, "validate", "--spec-dir", dir)
			if err == nil {
				t.Fatalf("want exit 1\noutput: %s", out)
			}
			report := parseReport(t, out)
			var schemaErrs []validator.ValidationError
			for _, e := range report.Errors {
				if e.Check == "schema" {
					schemaErrs = append(schemaErrs, e)
				}
				if strings.Contains(e.Path, bare) {
					t.Fatalf("no entry may name %s, got %+v", bare, e)
				}
			}
			if len(schemaErrs) != 1 {
				t.Fatalf("want exactly one schema entry, got %d: %+v", len(schemaErrs), report.Errors)
			}
			if schemaErrs[0].Path != tt.wantPath {
				t.Fatalf("want path %q, got %q", tt.wantPath, schemaErrs[0].Path)
			}

			if tt.restored == nil {
				delete(unit, tt.field)
			} else {
				unit[tt.field] = tt.restored
			}
			writeUnits(t, path, doc)
			if out, err := runSpex(t, "validate", "--spec-dir", dir); err != nil {
				t.Fatalf("restored copy: want exit 0, got %v\noutput: %s", err, out)
			}
		})
	}
}
