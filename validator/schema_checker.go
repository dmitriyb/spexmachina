package validator

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/dmitriyb/spexmachina/schema"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// compiledSchemas holds precompiled JSON Schemas for project.json, module.json
// and the units file. units is nil, with unitsFile empty, when the resolved
// profile declares no units file.
type compiledSchemas struct {
	project   *jsonschema.Schema
	module    *jsonschema.Schema
	units     *jsonschema.Schema
	unitsFile string
}

// compileSchemas composes the project, module and units-file JSON Schemas from the
// given resolved profile and compiles them. Composition and compilation
// happen once per CheckSchema call and are reused for every file that call
// validates, so a spec of a hundred modules costs one compilation and one
// validation call per file. The result is not cached across calls: the
// composed schema depends on the profile the caller's spec directory
// resolves, which can differ from one call to the next.
func compileSchemas(profile *schema.Profile) (*compiledSchemas, error) {
	c := jsonschema.NewCompiler()

	projBytes, err := schema.ComposeProjectSchema(profile.ProjectNodeTypes(), profile.Edges)
	if err != nil {
		return nil, fmt.Errorf("validator: compose project schema: %w", err)
	}
	projDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(projBytes))
	if err != nil {
		return nil, fmt.Errorf("validator: parse project schema: %w", err)
	}
	if err := c.AddResource("project.schema.json", projDoc); err != nil {
		return nil, fmt.Errorf("validator: add project schema: %w", err)
	}

	modBytes, err := schema.ComposeModuleSchema(profile.ModuleNodeTypes(), profile.Edges)
	if err != nil {
		return nil, fmt.Errorf("validator: compose module schema: %w", err)
	}
	modDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(modBytes))
	if err != nil {
		return nil, fmt.Errorf("validator: parse module schema: %w", err)
	}
	if err := c.AddResource("module.schema.json", modDoc); err != nil {
		return nil, fmt.Errorf("validator: add module schema: %w", err)
	}

	projSchema, err := c.Compile("project.schema.json")
	if err != nil {
		return nil, fmt.Errorf("validator: compile project schema: %w", err)
	}
	modSchema, err := c.Compile("module.schema.json")
	if err != nil {
		return nil, fmt.Errorf("validator: compile module schema: %w", err)
	}

	cs := &compiledSchemas{project: projSchema, module: modSchema}

	// A profile declaring no units file composes no units schema.
	unitsBytes, err := schema.ComposeUnitsSchema(profile)
	if err != nil {
		return nil, fmt.Errorf("validator: compose units schema: %w", err)
	}
	if unitsBytes != nil {
		unitsDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(unitsBytes))
		if err != nil {
			return nil, fmt.Errorf("validator: parse units schema: %w", err)
		}
		if err := c.AddResource("units.schema.json", unitsDoc); err != nil {
			return nil, fmt.Errorf("validator: add units schema: %w", err)
		}
		if cs.units, err = c.Compile("units.schema.json"); err != nil {
			return nil, fmt.Errorf("validator: compile units schema: %w", err)
		}
		cs.unitsFile = profile.UnitsFileName()
	}

	return cs, nil
}

// CheckSchema validates project.json, all module.json files and the units
// files beside them in specDir
// against the JSON Schemas composed from the spec directory's resolved
// profile. It returns all violations found.
//
// The profile is resolved before any schema is compiled, so a malformed
// profile.json is reported as a single early failure naming the profile
// file, never as a cascade of conformance errors against a half-composed
// schema.
func CheckSchema(specDir string) []ValidationError {
	return CheckSchemaFS(os.DirFS(specDir))
}

// CheckSchemaFS is CheckSchema's in-memory-tree counterpart: it validates
// reading fsys rather than a directory on disk.
func CheckSchemaFS(fsys fs.FS) []ValidationError {
	profile, perr := schema.ResolveProfileFS(fsys)
	if perr != nil {
		return []ValidationError{{
			Check:    "schema",
			Severity: "error",
			Path:     "profile.json",
			Message:  perr.Error(),
		}}
	}

	schemas, err := compileSchemas(profile)
	if err != nil {
		return []ValidationError{{
			Check:    "schema",
			Severity: "error",
			Path:     "",
			Message:  err.Error(),
		}}
	}

	var errs []ValidationError

	// Validate project.json.
	projErrs, projData := validateFile(fsys, "project.json", "project.json", schemas.project)
	errs = append(errs, projErrs...)

	// If project.json failed to read or parse, we can't discover modules,
	// and no units file is opened.
	if projData == nil {
		return errs
	}

	errs = append(errs, validateUnitsFile(fsys, "", schemas)...)

	// Extract module paths from project.json to validate each module.json.
	modulePaths, extractErr := extractModulePaths(projData)
	if extractErr != nil {
		errs = append(errs, ValidationError{
			Check:    "schema",
			Severity: "error",
			Path:     "project.json",
			Message:  fmt.Sprintf("extract module paths: %s", extractErr),
		})
		return errs
	}

	for _, modPath := range modulePaths {
		modFilePath := path.Join(modPath, "module.json")
		displayPath := modPath + "/module.json"
		modErrs, _ := validateFile(fsys, modFilePath, displayPath, schemas.module)
		errs = append(errs, modErrs...)
		errs = append(errs, validateUnitsFile(fsys, modPath, schemas)...)
	}

	return errs
}

// validateUnitsFile validates the units file beside project.json (dir "") or
// beside a module.json (dir the module's path) against the composed units
// schema. A profile declaring no units file reads none, and a units file
// that does not exist is no error — only a file that is present is held to
// the schema.
func validateUnitsFile(fsys fs.FS, dir string, schemas *compiledSchemas) []ValidationError {
	if schemas.units == nil {
		return nil
	}
	filePath, displayPath := schemas.unitsFile, schemas.unitsFile
	if dir != "" {
		filePath = path.Join(dir, schemas.unitsFile)
		displayPath = dir + "/" + schemas.unitsFile
	}
	if _, err := fs.Stat(fsys, filePath); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	errs, _ := validateFile(fsys, filePath, displayPath, schemas.units)
	return errs
}

// validateFile reads a JSON file, validates it against a compiled schema,
// and returns any violations plus the parsed JSON (nil if read/parse failed).
func validateFile(fsys fs.FS, filePath, displayPath string, sch *jsonschema.Schema) ([]ValidationError, any) {
	data, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return []ValidationError{{
			Check:    "schema",
			Severity: "error",
			Path:     displayPath,
			Message:  fmt.Sprintf("read file: %s", err),
		}}, nil
	}

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return []ValidationError{{
			Check:    "schema",
			Severity: "error",
			Path:     displayPath,
			Message:  fmt.Sprintf("invalid JSON: %s", err),
		}}, nil
	}

	err = sch.Validate(doc)
	if err == nil {
		return nil, doc
	}

	valErr, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []ValidationError{{
			Check:    "schema",
			Severity: "error",
			Path:     displayPath,
			Message:  err.Error(),
		}}, doc
	}

	return flattenValidationErrors(valErr, displayPath), doc
}

// flattenValidationErrors converts a jsonschema.ValidationError tree into a
// flat list of ValidationError values. It walks DetailedOutput rather than
// BasicOutput: BasicOutput's flattening collapses a single-cause $ref hop
// (e.g. "components[0]" dereferencing the component schema) by discarding
// the dereferenced cause's own message and substituting the $ref node's
// generic "validation failed" — losing which property actually failed.
// DetailedOutput preserves the tree so the leaf's real message survives.
func flattenValidationErrors(valErr *jsonschema.ValidationError, displayPath string) []ValidationError {
	var errs []ValidationError
	collectLeafErrors(valErr.DetailedOutput(), displayPath, &errs)
	// If the tree produced no leaf errors, fall back to the top-level error.
	if len(errs) == 0 {
		errs = append(errs, ValidationError{
			Check:    "schema",
			Severity: "error",
			Path:     displayPath,
			Message:  valErr.Error(),
		})
	}
	return errs
}

// collectLeafErrors recursively walks an OutputUnit tree, appending one
// ValidationError per leaf (a unit with no nested Errors).
func collectLeafErrors(unit *jsonschema.OutputUnit, displayPath string, errs *[]ValidationError) {
	if len(unit.Errors) > 0 {
		for i := range unit.Errors {
			collectLeafErrors(&unit.Errors[i], displayPath, errs)
		}
		return
	}
	if unit.Error == nil {
		return
	}
	msg := requiredMessage(unit.Error)
	if msg == "" {
		return
	}
	path := displayPath
	if unit.InstanceLocation != "" {
		path = displayPath + ":" + unit.InstanceLocation
	}
	*errs = append(*errs, ValidationError{
		Check:      "schema",
		Severity:   "error",
		Path:       path,
		Message:    msg,
		SchemaPath: unit.KeywordLocation,
	})
}

// requiredMessage formats a leaf error's message, spelling out "required"
// for a missing-property violation instead of the underlying library's
// "missing property 'x'" wording, which never says "required" explicitly.
func requiredMessage(e *jsonschema.OutputError) string {
	req, ok := e.Kind.(*kind.Required)
	if !ok {
		return e.String()
	}
	quoted := make([]string, len(req.Missing))
	for i, m := range req.Missing {
		quoted[i] = "'" + m + "'"
	}
	if len(quoted) == 1 {
		return fmt.Sprintf("missing required property %s", quoted[0])
	}
	return fmt.Sprintf("missing required properties %s", strings.Join(quoted, ", "))
}

// extractModulePaths extracts module paths from parsed project.json data
// using type assertions (no marshal/unmarshal roundtrip needed).
func extractModulePaths(projData any) ([]string, error) {
	obj, ok := projData.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("project data is not an object")
	}
	modsRaw, ok := obj["modules"]
	if !ok {
		return nil, nil
	}
	mods, ok := modsRaw.([]any)
	if !ok {
		return nil, fmt.Errorf("modules field is not an array")
	}
	var paths []string
	for _, m := range mods {
		modObj, ok := m.(map[string]any)
		if !ok {
			continue
		}
		p, ok := modObj["path"].(string)
		if !ok {
			continue
		}
		paths = append(paths, strings.TrimRight(p, "/"))
	}
	return paths, nil
}
