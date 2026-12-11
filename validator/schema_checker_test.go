package validator

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitriyb/spexmachina/schema"
)

// REQ-1: JSON schema conformance — validate project.json and module.json
// against their JSON Schemas. Report all violations, not just the first.

func TestREQ1_ValidSpecReturnsNoErrors(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "valid"))
	if len(errs) > 0 {
		t.Fatalf("expected no errors for valid spec, got %d: %v", len(errs), errs)
	}
}

// S2: project.json missing required "name" field — the fixture's only
// mutation is the removed field, so the error set is closed at one.

func TestS2_MissingRequiredProjectField(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "missing_name"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if e.Severity != "error" {
		t.Fatalf("expected severity=error, got %q", e.Severity)
	}
	if e.Path != "project.json" {
		t.Fatalf("expected path %q, got %q", "project.json", e.Path)
	}
	if !strings.Contains(e.Message, "name") {
		t.Fatalf("expected message mentioning 'name', got %q", e.Message)
	}
	if !strings.Contains(e.Message, "required") {
		t.Fatalf("expected message to indicate a required-field violation, got message=%q", e.Message)
	}
}

// S3: module.json component missing required "id" field — the fixture's
// only mutation is the removed field, so the error set is closed at one,
// and the path names the violating component (components[0]) — a
// "required" violation's instance location is the parent object, since the
// missing property has no location of its own to point at.

func TestS3_ModuleComponentMissingRequiredID(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "bad_module"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if !strings.Contains(e.Path, "core/module.json") {
		t.Fatalf("expected path referencing core/module.json, got %q", e.Path)
	}
	if !strings.Contains(e.Path, "components/0") {
		t.Fatalf("expected path referencing components[0], got %q", e.Path)
	}
	if !strings.Contains(e.Message, "id") {
		t.Fatalf("expected message identifying the missing 'id' property, got %q", e.Message)
	}
}

// E3: module.json missing entirely — the fixture's only mutation is the
// absent file, so the error set is closed at one.

func TestREQ1_MissingModuleJSONFile(t *testing.T) {
	// project.json references a module whose module.json does not exist.
	errs := CheckSchema(filepath.Join("testdata", "missing_module_json"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if !strings.Contains(e.Path, "core/module.json") || !strings.Contains(e.Message, "read file") {
		t.Fatalf("expected read error for core/module.json, got: %v", e)
	}
}

func TestREQ1_MultipleViolationsReported(t *testing.T) {
	// project.json has multiple violations: missing "name", bad id type, missing module name.
	errs := CheckSchema(filepath.Join("testdata", "multi_error"))
	if len(errs) < 2 {
		t.Fatalf("expected multiple errors, got %d: %v", len(errs), errs)
	}
}

// E1: spec directory does not exist — the fixture's only mutation is the
// absent directory, so the error set is closed at one.

func TestREQ1_MissingProjectJSON(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "nonexistent"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if !strings.Contains(e.Message, "read file") {
		t.Fatalf("expected read file error, got: %s", e.Message)
	}
}

func TestREQ1_AllErrorsHaveSchemaCheck(t *testing.T) {
	// Verify all errors from CheckSchema are tagged with check="schema".
	dirs := []string{"missing_name", "bad_module", "multi_error"}
	for _, dir := range dirs {
		t.Run(dir, func(t *testing.T) {
			errs := CheckSchema(filepath.Join("testdata", dir))
			for _, e := range errs {
				if e.Check != "schema" {
					t.Fatalf("expected check=schema, got %q for error: %v", e.Check, e)
				}
				if e.Severity != "error" {
					t.Fatalf("expected severity=error, got %q for error: %v", e.Severity, e)
				}
			}
		})
	}
}

// S5: module.json with malformed identity-hash id — every id field is a
// string constrained by the identity-hash pattern, so a value that doesn't
// match it is reported as a pattern violation, not a type mismatch.

func TestS5_MalformedIdentityHashID(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "malformed_id"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if !strings.Contains(e.Path, "requirements/0/id") {
		t.Fatalf("expected path referencing requirements/0/id, got %q", e.Path)
	}
}

// S6: project.json with an unknown extra field — the schema forbids
// additional properties at the root, so the extra field is one violation.

func TestS6_UnknownExtraFieldRejected(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "extra_field"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if e.Path != "project.json" {
		t.Fatalf("expected path %q, got %q", "project.json", e.Path)
	}
}

// E2: project.json is not valid JSON — a parse failure, not a panic, and no
// module.json is opened since the module list can't be discovered.

func TestE2_ProjectJSONParseFailure(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "invalid_json"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if e.Path != "project.json" {
		t.Fatalf("expected path %q, got %q", "project.json", e.Path)
	}
	if !strings.Contains(e.Message, "invalid JSON") {
		t.Fatalf("expected a JSON parse failure message, got %q", e.Message)
	}
}

// S16: conformance runs against the profile-composed schemas — a profile
// declaring an additional module-scoped type is accepted, and the same
// module.json fails under the default profile once the profile is removed.

func TestS16_ConformanceAgainstProfileComposedSchema(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "schema_profile_endpoint"))
	if len(errs) != 0 {
		t.Fatalf("expected no errors with the profile declaring 'endpoint', got %d: %v", len(errs), errs)
	}
}

func TestS16_SameModuleFailsUnderDefaultProfile(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "schema_profile_endpoint_no_profile"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error without the profile, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if !strings.Contains(e.Path, "alpha/module.json") {
		t.Fatalf("expected path referencing alpha/module.json, got %q", e.Path)
	}
	if !strings.Contains(e.SchemaPath, "additionalProperties") || !strings.Contains(e.Message, "endpoints") {
		t.Fatalf("expected an additionalProperties error naming endpoints, got message=%q schema_path=%q", e.Message, e.SchemaPath)
	}
}

// S17: a malformed profile fails before any conformance check runs — one
// error naming profile.json, and zero schema-conformance errors even though
// the baseline project.json and module.json are otherwise valid.

func TestS17_MalformedProfileFailsBeforeConformance(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "schema_profile_malformed"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if e.Path != "profile.json" {
		t.Fatalf("expected path %q, got %q", "profile.json", e.Path)
	}
}

// S4: violations in project.json and in a module.json are both reported —
// not just the first file examined.

func TestS4_MultipleViolationsAcrossFiles(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "s4_multi_file_errors"))
	if len(errs) < 2 {
		t.Fatalf("expected at least 2 errors, one per file, got %d: %v", len(errs), errs)
	}
	var sawProject, sawModule bool
	for _, e := range errs {
		if e.Path == "project.json" {
			sawProject = true
		}
		if strings.Contains(e.Path, "alpha/module.json") {
			sawModule = true
		}
	}
	if !sawProject {
		t.Fatalf("expected an error referencing project.json, got: %v", errs)
	}
	if !sawModule {
		t.Fatalf("expected an error referencing alpha/module.json, got: %v", errs)
	}
}

// S15: schema checks run across multiple modules with per-module error
// attribution — alpha is fully valid, beta carries a schema violation, and
// the errors returned name only the module that actually violates the schema.

func TestS15_SchemaChecksAcrossMultipleModules(t *testing.T) {
	errs := CheckSchema(filepath.Join("testdata", "schema_multi_module"))
	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
	}
	e := errs[0]
	if e.Check != "schema" {
		t.Fatalf("expected check=schema, got %q", e.Check)
	}
	if !strings.Contains(e.Path, "beta/module.json") {
		t.Fatalf("expected error referencing beta/module.json, got %q", e.Path)
	}
	for _, e := range errs {
		if strings.Contains(e.Path, "alpha") {
			t.Fatalf("expected no error referencing alpha, got: %v", errs)
		}
	}
}

func TestREQ9_SelfValidate(t *testing.T) {
	// Validate spex-machina's own spec directory.
	specDir := filepath.Join("..", "spec")
	errs := CheckSchema(specDir)
	if len(errs) > 0 {
		t.Fatalf("spex-machina's own spec should be valid, got %d errors: %v", len(errs), errs)
	}
}

// S19: units files are held by the composed units schema. The baseline is
// the format fixture — a project claims.json and an alpha claims.json, with
// beta and gamma carrying their own — each copy breaks one unit's shape.

func TestS19_UnitsFilesConformToComposedSchema(t *testing.T) {
	base := newFmtFixture(t)
	if errs := CheckSchemaFS(base.fs(t)); len(errs) != 0 {
		t.Fatalf("baseline: expected no schema errors, got %v", errs)
	}

	tests := []struct {
		name     string
		file     string
		id       string
		field    string
		broken   any
		restored any
		wantPath string
	}{
		{"alpha unit kind remark", alphaUnitsFile, uC1, "kind", "remark", "statement", alphaUnitsFile + ":/units/2/kind"},
		{"alpha term retired a string", alphaUnitsFile, uTerm, "retired", "summary", []string{"summary"}, alphaUnitsFile + ":/units/1/retired"},
		{"project exit code value a string", projectUnits, uExit0, "value", "zero", 0, projectUnits + ":/units/0/value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFmtFixture(t)
			u := f.unit(t, tt.id)
			u[tt.field] = tt.broken
			errs := CheckSchemaFS(f.fs(t))
			if len(errs) != 1 {
				t.Fatalf("expected exactly 1 error, got %d: %v", len(errs), errs)
			}
			e := errs[0]
			if e.Check != "schema" || e.Severity != "error" {
				t.Fatalf("expected a schema error, got check=%q severity=%q", e.Check, e.Severity)
			}
			if e.Path != tt.wantPath {
				t.Fatalf("expected path %q, got %q", tt.wantPath, e.Path)
			}
			if e.SchemaPath == "" {
				t.Fatalf("expected a schema_path, got none: %v", e)
			}
			if strings.Contains(e.Path, "beta") {
				t.Fatalf("beta must not be named: %v", e)
			}

			u[tt.field] = tt.restored
			if errs := CheckSchemaFS(f.fs(t)); len(errs) != 0 {
				t.Fatalf("restored copy: expected no errors, got %v", errs)
			}
		})
	}
}

// A module without a units file is untouched by the check: its absence is
// no error.
func TestS19_ModuleWithoutUnitsFileIsNotAnError(t *testing.T) {
	f := newFmtFixture(t)
	delete(f.units, "beta/claims.json")
	if errs := CheckSchemaFS(f.fs(t)); len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
}

// A units file that cannot be parsed is a schema entry at that file, and
// does not stop the other files being checked.
func TestS19_UnparseableUnitsFile(t *testing.T) {
	f := newFmtFixture(t)
	m := f.fs(t)
	m["beta/claims.json"] = []byte("{not json")
	m["gamma/module.json"] = []byte("{}")
	errs := CheckSchemaFS(m)
	var sawUnits, sawGamma bool
	for _, e := range errs {
		if e.Check != "schema" {
			t.Fatalf("unexpected check %q", e.Check)
		}
		if e.Path == "beta/claims.json" && strings.Contains(e.Message, "invalid JSON") {
			sawUnits = true
		}
		if strings.HasPrefix(e.Path, "gamma/module.json") {
			sawGamma = true
		}
	}
	if !sawUnits || !sawGamma {
		t.Fatalf("expected units-file parse entry and gamma module entry, got %v", errs)
	}
}

// A project.json that cannot be parsed yields that single entry: no units
// file is opened.
func TestS19_UnparseableProjectOpensNoUnitsFile(t *testing.T) {
	f := newFmtFixture(t)
	m := f.fs(t)
	m["project.json"] = []byte("{not json")
	m[projectUnits] = []byte("{also not json")
	errs := CheckSchemaFS(m)
	if len(errs) != 1 || errs[0].Path != "project.json" {
		t.Fatalf("expected the single project.json entry, got %v", errs)
	}
}

// A profile declaring no units file composes no units schema, and none is
// read: a malformed claims.json beside project.json goes unexamined.
func TestS19_NoUnitsFileDeclaredReadsNone(t *testing.T) {
	f := newFmtFixture(t)
	m := f.fs(t)
	p := schema.DefaultProfile()
	p.UnitsFile = nil
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	m["profile.json"] = data
	m[projectUnits] = []byte("{not json")
	m[alphaUnitsFile] = []byte("{not json")
	for _, e := range CheckSchemaFS(m) {
		if strings.Contains(e.Path, "claims.json") {
			t.Fatalf("units file read despite no declaration: %v", e)
		}
		if e.Path == "profile.json" {
			t.Fatalf("test profile did not resolve: %v", e)
		}
	}
}
