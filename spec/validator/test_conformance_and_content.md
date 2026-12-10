# Conformance and Content Tests

Integration and acceptance test scenarios for SchemaChecker (component 1) and ContentResolver (component 2).

## Setup

Each scenario reads one checked-in fixture directory under `validator/testdata/`. A fixture is a complete spec — `project.json`, its module directories, its content files — already carrying the mutation or mutations the scenarios that read it name.

### Shared Assertions


- Every scenario asserts the `check` field is `"schema"` or `"content"` as appropriate.
- Scenarios whose fixture has a closed error set assert the exact count; the rest assert that a matching error is present among those returned.
- `path` on a content error is the declaring node — `<module>/module.json:/<kind>s/<node name>/content` — and on a schema error is `<file>` or `<file>:<JSON pointer>`. Scenarios that assert it name the expected value.

---

## Scenarios

### S15: Schema and content checks run on multiple modules

**Given** a project with two modules `alpha` and `beta`. `alpha` is fully valid. `beta/module.json` has a schema violation and a missing content file.
**When** `CheckSchema` and `CheckContentPaths` are both called.
**Then** `CheckSchema` returns one error referencing `beta/module.json`. `CheckContentPaths` returns one error referencing the missing file in `beta/`. No errors reference `alpha`.

### S16: Conformance runs against the profile-composed schemas

**Given** the baseline fixture plus a `spec/profile.json` declaring an additional module-scoped `endpoint` type, and `alpha/module.json` carrying an `endpoints` array conforming to the envelope.
**When** `CheckSchema(specDir)` is called.
**Then** zero errors — the schema validated against is composed from the resolved profile, so the declared array is accepted; removing the profile file and re-running yields one `additionalProperties` error at `alpha/module.json`, because the default profile does not declare the type. `schema_path` values in the error point into the generated document, so interpreting them requires the profile the run resolved.

### S17: Malformed profile fails before any conformance check

**Given** the baseline fixture plus a `spec/profile.json` that is not valid JSON.
**When** the validation pipeline runs.
**Then** one error naming `spec/profile.json` and the parse defect, and zero schema-conformance errors — composition happens once per run before any check, so a broken profile never surfaces as a cascade of conformance failures against a half-composed schema.

### S18: Content resolution walks the declared content-bearing types

**Given** a `spec/profile.json` declaring an `endpoint` type that requires a content leaf, and `alpha/module.json` with an endpoint whose `content` names a missing file.
**When** `CheckContentPaths(specDir)` is called.
**Then** one `content` error for the endpoint's declared path — ContentResolver walks whichever types the resolved profile marks content-bearing, not a fixed three; under the default profile the walked set is exactly components, data_flows and test_sections.

### S19: Units files are held by the composed units schema

**Given** a fixture spec at `spec_version` 2, otherwise valid, whose module `alpha` carries a `claims.json` beside its `module.json` and whose module `beta` carries none, with a project `claims.json` holding one `exit_code` unit; and three copies of it, each breaking one unit's shape against the composed units schema — a unit of `alpha` with `kind` `remark`, a `term` of `alpha` with `retired` given as a string instead of a list, the project's exit code with `value` given as a string.
**When** `spex validate` is run over the fixture, over each broken copy, and over each copy with the field restored.
**Then** the fixture and every restored copy exit 0. Each broken copy exits 1 with exactly one `check: "schema"` entry, its `path` the units file followed by the JSON pointer to the unit's index and the field — `alpha/claims.json:/units/<index>/kind`, `alpha/claims.json:/units/<index>/retired`, `claims.json:/units/0/value`. No entry names `beta`: a module without a units file is untouched by the check, and the absence is no error. The three copies are S28's breakages in [[96f944302b78|Schema validation tests]], so these runs assert that scenario's `spex validate` half.

---


## Edge Cases

No module-level scenarios remain in this section; the case-level checks that were here live in Go `_test.go` files beside the component.
