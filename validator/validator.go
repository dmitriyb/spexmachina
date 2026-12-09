// Package validator validates spec directories against JSON Schemas and
// structural rules. Each checker produces []ValidationError; the caller
// aggregates results from all checkers.
//
// The shapes here are the contract of spec/validator/flow_validation_pipeline.md.
// Eleven checks run in a fixed order, none short-circuiting on an earlier
// one's entries: schema, content, link, id, id_derivation, dag,
// name_consistency, test_coverage, requirement_coverage, coupled_section,
// format. A check emits ValidationError entries on the shared list; the two
// that disclose as well as refuse — requirement_coverage and format — also
// emit ValidationNote values, accumulated separately and handed to Report
// with the entries.
//
// TODO(bead:spexmachina-ooeu.19): FormatChecker — the `format` check (format v1
// conformance over every module carrying a units file and the project's units,
// plus its similarity notes) is not yet implemented; it emits entries under
// Check "format" and notes in the ValidationNote shape below.
package validator

// ValidationError represents a single validation violation found by any checker.
//
// Every checker emits violations at severity "error"; there are no warning
// sites left in this package. Severity is retained as a stable part of the
// `spex validate` JSON contract, not as a way to downgrade a violation.
type ValidationError struct {
	Check      string `json:"check"`                 // which checker produced this: "schema", "content", "link", "id", "id_derivation", "dag", "name_consistency", "test_coverage", "requirement_coverage", "coupled_section", "format"
	Severity   string `json:"severity"`              // always "error"
	Path       string `json:"path"`                  // location in the spec, e.g. "project.json:/modules/0/name"
	Message    string `json:"message"`               // human-readable description
	SchemaPath string `json:"schema_path,omitempty"` // JSON Schema path that was violated
}

// ValidationNote is a disclosure a checker files alongside its validation
// entries. It carries no severity, is never counted in error_count, and never
// touches the exit code: it stands where an error would have been on a
// declared gap, not a synonym for one. It mirrors the three-key shape a
// `spex diff` note carries, so the two commands publish one disclosure
// vocabulary.
type ValidationNote struct {
	Type    string   `json:"type"`    // the disclosure kind, e.g. "pending_derivation"
	Message string   `json:"message"` // human-readable disclosure
	Related []string `json:"related,omitempty"` // identity hashes the note concerns
}
