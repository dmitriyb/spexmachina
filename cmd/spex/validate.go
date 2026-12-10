package main

import (
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/dmitriyb/spexmachina/schema"
	"github.com/dmitriyb/spexmachina/validator"
	"github.com/spf13/cobra"
)

func newValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Validate spec directory structure",
		Args:  cobra.NoArgs,
		RunE:  runValidateE,
	}
}

func runValidateE(cmd *cobra.Command, args []string) error {
	specDir, err := resolveSpecDir(cmd)
	if err != nil {
		return err
	}

	// The profile is resolved once per invocation, ahead of any check: a
	// malformed profile.json is refused here, in one early error, rather
	// than surfacing as a cascade of per-check schema-conformance failures
	// once every checker resolves it internally. See
	// arch_profile_loader.md "Resolution happens once per run before any
	// check" and diff.go's identical pre-flight.
	profile, err := schema.ResolveProfile(specDir)
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	// The spec format version is checked next, still ahead of any conformance
	// check: an out-of-range spec_version, or a units file under a version
	// that does not admit one, is one message naming project.json.
	if err := schema.CheckSpecFormat(specDir, profile); err != nil {
		return fmt.Errorf("validate: %w", err)
	}

	var errs []validator.ValidationError
	var notes []validator.ValidationNote
	errs = append(errs, validator.CheckSchema(specDir)...)
	errs = append(errs, validator.CheckContentPaths(specDir)...)
	errs = append(errs, validator.CheckLinks(specDir)...)
	errs = append(errs, validator.CheckIDs(specDir)...)
	errs = append(errs, validator.CheckIDDerivation(specDir)...)
	errs = append(errs, validator.CheckDAG(specDir)...)
	errs = append(errs, validator.CheckNameConsistency(specDir)...)
	errs = append(errs, validator.CheckTestCoverage(specDir)...)
	reqCovErrs, reqCovNotes := validator.CheckRequirementCoverage(specDir)
	errs = append(errs, reqCovErrs...)
	notes = append(notes, reqCovNotes...)
	errs = append(errs, validator.CheckCoupledSections(specDir)...)
	// The eleventh check, `format`: a spec with no units file yields nothing,
	// so appending it changes no report for an unmigrated spec. Its
	// near-duplicate disclosures travel as notes and never touch the exit status.
	fmtErrs, fmtNotes := validator.CheckFormat(specDir)
	errs = append(errs, fmtErrs...)
	notes = append(notes, fmtNotes...)

	isTTY := term.IsTerminal(int(os.Stdout.Fd()))
	report, err := validator.Report(errs, notes, os.Stdout, isTTY)
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}

	// Exit status is read off the report that was just serialized, so it can
	// never disagree with the `valid` field the caller sees on stdout.
	if !report.Valid {
		return fmt.Errorf("validation failed")
	}
	return nil
}
