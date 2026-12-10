package schema

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// unitsSpecVersion is the spec format version that admits units files.
const unitsSpecVersion = 2

// CheckSpecFormat enforces the spec format version range for the spec at
// specDir, before any other check: a project.json declaring a spec_version
// outside MinSpecVersion to MaxSpecVersion fails with one message naming the
// file, the version and the supported range, and a spec holding any units
// file — one beside project.json or beside a declared module — while
// declaring less than 2 fails with one message naming project.json. An
// absent spec_version means 1. A project.json that is missing or will not
// decode is not this check's to report: it returns nil and the conformance
// checks name the defect.
func CheckSpecFormat(specDir string, p *Profile) error {
	data, err := os.ReadFile(filepath.Join(specDir, "project.json"))
	if err != nil {
		return nil
	}
	var doc struct {
		SpecVersion *int `json:"spec_version"`
		Modules     []struct {
			Path string `json:"path"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil
	}

	version := 1
	if doc.SpecVersion != nil {
		version = *doc.SpecVersion
	}
	if version < MinSpecVersion || version > MaxSpecVersion {
		return fmt.Errorf("project.json: spec_version %d is outside the supported range %d to %d", version, MinSpecVersion, MaxSpecVersion)
	}
	if version >= unitsSpecVersion || p == nil || p.UnitsFile == nil {
		return nil
	}

	file := p.UnitsFile.File
	candidates := []string{file}
	for _, m := range doc.Modules {
		if m.Path != "" {
			candidates = append(candidates, filepath.Join(m.Path, file))
		}
	}
	for _, rel := range candidates {
		if _, err := os.Stat(filepath.Join(specDir, rel)); err == nil {
			return fmt.Errorf("project.json: spec_version %d is below the version %d that units files require, but the spec holds %s", version, unitsSpecVersion, filepath.ToSlash(rel))
		}
	}
	return nil
}
