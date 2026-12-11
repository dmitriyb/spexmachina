# Schema Loading Tests

Integration and acceptance tests for SchemaLoader, ProfileLoader, JournalLineSchema and TaskStateSchema — the two document schemas are exercised through the commands that validate journal lines and task-state artifacts against them (J1, T1). The SchemaLoader is the Go package (`schema/schema.go`) that embeds the schema frame, the default profile document `defaultProfile.json`, the journal-line schema `journal-line.schema.json` and the task-state schema `task-state.schema.json` via `go:embed`, composes the effective project, module and units-file schemas, and exposes them through `ProjectSchema()`, `ModuleSchema()`, `UnitsSchema()`, `JournalLineSchema()` and `TaskStateSchema()` functions — the three composed reads, the project, module and units-file schemas, take no arguments and always compose from the built-in default profile, consulting no file. It also exposes the `IdentityHash(parts ...string) string` function that defines what spec node IDs look like. ProfileLoader owns the file-backed resolution: it reads `spec/profile.json` when present, falls back to the built-in default profile otherwise, validates the document, and exposes the resolved profile. A caller that needs a project's own profile reflected in the composed schemas takes the resolve-then-compose path — ProfileLoader's resolution handed to the composition entry points directly — which the P-scenarios below exercise; the zero-argument reads are the default-profile convenience over the same composition.

These tests verify that the embedding is deterministic, that the composed project and module schemas reproduce the shipped static documents under the default profile, and that profile resolution and composition behave as declared.

## Setup

### Build Preconditions


- The `schema` package compiles successfully (`go build ./schema/...`).
- The `go:embed` directive references `project.schema.json`, `module.schema.json`, `journal-line.schema.json`, `task-state.schema.json` and `defaultProfile.json`, all of which exist in the `schema/` directory at build time.
- No external file system access is needed at runtime — schemas are baked into the binary.

## Scenarios

No module-level scenarios remain in this section; the case-level checks that were here live in Go `_test.go` files beside the component.

## Edge Cases

### E3: Schema content is deterministic across builds

**Given** the same `schema` package source built twice, with no runtime file system access.

**Steps:**
1. Build the binary, call `ProjectSchema()`, store the SHA-256 hash.
2. Build again (same source), call `ProjectSchema()`, compute hash.

**Expected:** Hashes are identical.

**Verifies:** The embed process is deterministic. This matters because the merkle module will hash schema files — non-deterministic embedding would break snapshot reproducibility.

## IdentityHash Scenarios

No module-level scenarios remain in this section; the case-level checks that were here live in Go `_test.go` files beside the component.

## ProfileLoader Scenarios

These scenarios cover profile resolution and the composition acceptance criterion. The spec directory used is a fixture; "the default profile" means the built-in declaration of today's ontology.

### P2: Composed schemas equal the shipped static documents (golden test)

**Given** the built-in default profile and the shipped static project and module schema documents standing as the golden records.

**Steps:** Resolve the default profile, compose the project and module schemas from it, and compare each against the shipped static schema document as a golden record — equal as JSON values, independent of formatting and key order, since the shipped copies are hand-formatted and the composer emits compact key-sorted JSON.
**Expected:** Both composed documents reproduce the shipped documents' content; a composition that does not is a test failure, not a tolerated drift.
**Verifies:** The acceptance criterion that the default profile reproduces the shipped documents exactly. The one deliberate on-disk change for existing project.json and module.json files is the requirement type's title-to-name rename — spec format version 1's break, which this comparison does not exercise.

### P4: A declared custom type reaches the composed schema

**Given** a valid `spec/profile.json` declaring a module-scoped `endpoint` type with plural key `endpoints`, a required content leaf, a text field carrying an enumeration and a reference field targeting `component`.

**Steps:** Place a valid `spec/profile.json` declaring an `endpoint` type, module-scoped, plural key `endpoints`, content leaf required, with a text field carrying an enumeration and a reference field targeting `component`. Resolve and compose the module schema.
**Expected:** The composed module schema's `properties` contains an `endpoints` array validated with the same envelope constraints (identity-hash id, name, required content) the built-in types get, and its entry definition carries one property per declared field — enum-constrained for the text field, an array of identity hashes for the reference field; `additionalProperties: false` still rejects any array the profile does not declare and any field the type does not.

### P5: Resolution is deterministic

**Given** one profile in both forms — the built-in default and a file-backed `spec/profile.json`.

**Steps:** Resolve the same profile (default and file-backed) twice.
**Expected:** Byte-identical resolved profiles and byte-identical composed schemas across runs.

### P6: A new reference field on a built-in type composes like any other

**Given** a `spec/profile.json` declaring the default ontology plus an `audits` reference field on the built-in `component` type, targeting `component`.

**Steps:** Place a `spec/profile.json` declaring the default ontology plus an `audits` reference field — one the built-in shape never carried — on the built-in `component` type, targeting `component`. Resolve the profile and compose the module schema.
**Expected:** Resolution succeeds and the composed component definition carries an `audits` array-of-identity-hash property beside the built-in fields.
**Verifies:** The interim rule refusing a new edge kind sourced at a built-in type is retired: built-in types compose from field declarations through the same path declared types take, so there is no frame-fixed definition left for a new field to be unable to reach. The v1 scenario asserting that refusal is superseded by this one.

### P7: A version 2 profile's conventions resolve, and a version 1 document gets the defaults

**Given** two fixture specs, each valid: one with a `spec/profile.json` at `profile_version` 2 declaring the default types plus `content_prefix` `ep_` and `leaf_sections` `Contract`, `Errors` on a module-scoped content-bearing `endpoint` type; one with a `spec/profile.json` at `profile_version` 1 declaring the default types and neither key.
**When** `spex validate` and then `spex profile show` are run over each.
**Then** both validate runs exit 0. Over the first, `spex profile show` prints `ep_` and the two headings, in that order, on `endpoint`, and `arch_`, `flow_`, `test_` with the default headings on the built-in content-bearing types. Over the second it prints the same built-in conventions filled in — resolution supplies them for a version 1 document — and the document it prints, written back as `spec/profile.json`, resolves to an equal document on the next run.

### P8: A profile outside the supported range, or carrying an unknown key, fails every command the same way

**Given** two fixture specs, each otherwise valid: one whose `spec/profile.json` declares `profile_version` 4; one at version 2 carrying a `leaf_sections` on the built-in `api` type, which has no content leaf, and a top-level key the format does not declare.
**When** `spex validate`, `spex diff`, `spex profile show` and `spex node add` are run over each.
**Then** over the first, every command exits 1 with one message on stderr naming the file, version 4 and the supported range 1 to 3, and no other output. Over the second, every command exits 1 with one message naming the file and the defective declaration — the key on a type that carries no content leaf, or the undeclared key — and no conformance error follows it: decoding is strict, and a malformed profile fails once, early, from every surface alike.


### P9: A version 3 profile's unit declarations resolve, and earlier versions resolve unchanged

**Given** five fixture specs, each valid and holding no units file: one with no `spec/profile.json`; one whose `spec/profile.json` is the default profile written at `profile_version` 2; one whose `spec/profile.json` is at `profile_version` 3 and declares the default types with `ordered` on `component`, `step_sections` `Steps` on `data_flow`, `slots` `usage` and `output` on `api`, the units file name `units.json` and a similarity threshold of 0.6; one at `profile_version` 3 declaring the default types and neither `units_file` nor `similarity_threshold`; one at `profile_version` 2 declaring a type of its own named `claim`.
**When** `spex validate` and then `spex profile show` are run over each.
**Then** every validate run exits 0. Over the first two, `spex profile show` prints the claim type at both scopes, the `ordered`, `step_sections` and `slots` declarations, `claims.json` and the default threshold — the version 3 declarations filled in by resolution — and over the second it prints the same document as over the first. Over the third it prints the declared file name, the declared threshold and exactly the declared marks. Over the fourth it prints no units file and the threshold the default profile document declares. Over the fifth it prints the declared `claim` type as declared, an ordinary type with no units file naming it.

### P10: A version 3 key in an earlier version, or a misplaced unit declaration, is malformed

**Given** five fixture specs, each otherwise valid: one at `profile_version` 2 whose `component` carries `ordered`; one at version 3 whose `api` carries `ordered`; one at version 3 whose `data_flow` names a step section absent from its `leaf_sections`; one at version 3 whose `component` carries `slots`; one at version 3 whose `units_file` names the file `sub/claims.json`.
**When** `spex validate` and `spex profile show` are run over each.
**Then** each exits 1 with one message on stderr naming `spec/profile.json` and the defective declaration — for the first, the key and the version 3 that introduced it — and no conformance error follows.

### V1: The spec format version range is checked, and a units file requires version 2

**Given** three fixture specs, each otherwise valid: one whose `project.json` declares `spec_version` 3; one declaring `spec_version` 1 with a `claims.json` beside one module's `module.json`; the same spec declaring `spec_version` 2.
**When** `spex validate` and `spex render --format json` are run over each.
**Then** over the first, both exit 1 with one message on stderr naming `project.json`, version 3 and the supported range 1 to 2, and no other output; over the second, both refuse with one message naming `project.json` and the version 2 a units file requires, before any conformance check; over the third, `spex validate` exits 0.

## JournalLineSchema Scenarios

### J1: A journal line that fails the schema stops every command that folds the journal
**Given** an initialised project whose `.spex/history.jsonl` carries, as its third line, a well-formed JSON object that violates the journal-line schema — an `event` outside the declared set.
**When** `spex map list` and then `spex plan` are executed over it.
**Then** each exits with the not-a-spex-project code before reading the store, stderr naming `spex doctor` (for `spex map list`, the offending line as well), and no output document is produced. The same line as valid JSON with a declared `event` is accepted by both.

## TaskStateSchema Scenarios

### T1: A task-state artifact that fails the schema is refused by plan
**Given** a `--tasks` file that is valid JSON but violates the task-state schema in one of three ways: an entry with `status: "closed"`, an envelope with `version: 2`, or the tracker's raw listing shape instead of `{version, tasks}`.
**When** `spex plan --diff <diff> --tasks <file>` is executed.
**Then** exit code is 1 and stderr names the input that failed — the `--tasks` file; no changeset is written. The same file with `version: 1` and only `open` / `in_progress` statuses is accepted.

