# Merkle Command Tests

Integration and acceptance tests for the `DiffCommand` (id `c8b958ec310d`).
Validates the CLI entry point `spex diff`, which wires together the internal
components (Hasher, TreeBuilder, SnapshotStore, DiffEngine, ImpactClassifier,
CompletenessChecker) and produces the user-facing diff and classification
output, including how far a unit's edit reaches through the leaves that carry it.

This test_section covers the single CLI surface the merkle module exposes.
There is no `spex hash` command — building and persisting the tree happens
inside `spex diff` (read) and `spex ingest`'s SnapshotSaver path (write); see
`flow_hash_computation.md`.

## Setup

All scenarios operate against a temporary spec directory with a complete, valid fixture:

```
tmpdir/
  project.json
  alpha/
    module.json
    arch_comp1.md        (component Comp1)
    test_comp1.md        (test_section Test1)
    flow_flow1.md        (data_flow Flow1, in the variant that exercises
                          the contract impact level)
```

Tests invoke the command programmatically (calling the command's `Run` function
with args, capturing stdout and stderr) rather than spawning a subprocess. This
enables reliable exit code checking and output assertion without PATH
dependencies.

Helper `runDiff(args ...string) (stdout, stderr string, exitCode int)` wraps
the command execution.

## Scenarios

### S1: `spex diff` on a freshly initialised project reports every leaf as added

**Given** the full fixture directory, initialised — the state directory exists,
seeded with the empty-tree snapshot and the empty journal
**When** `runDiff(tmpdir)` is called
**Then** exit code is 0
**And** stdout lists every spec leaf (component, data_flow, test_section,
requirement, meta) as `added`
**And** every change carries an impact classification consistent with its node type

**Rationale**: This is the bootstrap entry point — the first diff after
`spex init` and `spex validate` on a project being born. The everything-added
output comes from diffing against the empty tree init *seeded*, not from a
loader fallback: `SnapshotStore.Load` errors on an absent snapshot, and an
uninitialised directory is refused outright (E7). This drives the first
plan → adapter → ingest cycle that appends the first journal events and
writes the first real snapshot. Exercises Hasher, TreeBuilder,
SnapshotStore, DiffEngine, and ImpactClassifier end-to-end.

### S2: `spex diff --json` outputs structured JSON with full snapshot view

**Given** the full fixture directory, freshly initialised
**When** `runDiff(tmpdir, "--json")` is called
**Then** exit code is 0
**And** stdout is valid JSON
**And** the JSON is an object with `changes`, `errors` and `summary` keys, the
`changes` array carrying one entry per leaf with `path`, `type`, `impact`,
`module` and `node_type` fields
**And** the structure is suitable for piping to `spex plan` or `jq`

**Rationale**: Validates the `--json` flag for machine-readable output, which
is the contract `spex plan` consumes. Also covers the bootstrap-with-JSON
scenario — the same flag works whether the diff is empty, fully added, or
mixed.

### S3: `spex diff` after impl-only change reports a single modified leaf

**Given** the fixture directory with a snapshot from a previous complete
ingest run
**When** `alpha/test_comp1.md` is modified (content appended)
**And** `runDiff(tmpdir)` is called
**Then** exit code is 0
**And** stdout reports `alpha/test_comp1.md` (or its identity hash) as
`modified` with impact `impl_only`
**And** no other leaves are listed as changed
**And** the surrounding interior hashes (`alpha`, root) update
internally but are not surfaced as user-facing changes

**Rationale**: End-to-end test of the diff pipeline for the most common change
type. Validates that TreeBuilder rebuilds the current tree, SnapshotStore
loads the previous snapshot, DiffEngine finds the single changed leaf, and
ImpactClassifier labels it correctly.

### S4: `spex diff` after arch change

**Given** the fixture directory with a snapshot
**When** `alpha/arch_comp1.md` is modified
**And** `runDiff(tmpdir)` is called
**Then** stdout reports `alpha/arch_comp1.md` as `modified` with impact `arch_impl`

**Rationale**: Architecture changes have a higher impact level. Validates the
node-metadata classification in ImpactClassifier wired through DiffCommand —
the classifier reads the node type and module carried on each change, never a
filename or path.

### S5: `spex diff` after structural change

**Given** the fixture directory with a snapshot
**When** `alpha/module.json` is modified (e.g., a new component added to the JSON)
**And** `runDiff(tmpdir)` is called
**Then** stdout reports the change as `modified` with impact `structural`

**Rationale**: Structural changes are the highest impact level and trigger the
most downstream work (new tasks, new journal pairings).

### S6: `spex diff --snapshot <path>` uses explicit snapshot

**Given** the fixture directory and a snapshot file saved at a custom path `/tmp/custom-snapshot.json`
**When** `runDiff(tmpdir, "--snapshot", "/tmp/custom-snapshot.json")` is called
**Then** the diff is computed against the custom snapshot, not the resolved default inside `.spex/`

**Rationale**: The `--snapshot` flag (from `arch_diff_command.md`) allows
comparing against any previous state, not just the most recent snapshot.
Useful for comparing across branches or historical states. Also exercises
SnapshotStore.Load against a non-default path.

### S7: `spex diff` with multiple changes shows module-level aggregation

**Given** the fixture directory with a snapshot
**When** both `alpha/test_comp1.md` and `alpha/arch_comp1.md` are modified
**And** `runDiff(tmpdir, "--json")` is called
**Then** the JSON output lists both changes individually
**And** both changes have `module` set to alpha's module name
**And** `summary.by_impact` counts one `impl_only` and one `arch_impl`; the
command emits no per-module aggregate — a caller that wants alpha's max impact
computes it over the `changes` array

**Rationale**: Validates that DiffCommand wires through the module-level
aggregation logic from ImpactClassifier, giving users both per-file and
per-module impact views.

### S8: Full bootstrap-then-steady-state cycle through diff alone

**Given** a freshly initialised fixture directory
**When** `runDiff(tmpdir)` is called (reports everything as added)
**And** the plan + adapter + ingest cycle runs against that diff
(simulated by writing a complete-status receipts file and invoking
`spex ingest`, which causes SnapshotSaver to write the first snapshot)
**And** `alpha/test_comp1.md` and `alpha/arch_comp1.md` are modified
**And** `runDiff(tmpdir)` is called again (compares against the
ingest-written snapshot)
**And** another simulated complete ingest runs
**And** `runDiff(tmpdir)` is called once more
**Then** the first diff reports the full spec as added
**And** the second diff reports exactly two modified leaves
**And** the third diff reports zero changes (snapshot now matches current state)

**Rationale**: The complete bootstrap-and-steady-state usage cycle for the
merkle module's CLI surface. Proves that diff-then-ingest-then-diff converges
(no phantom changes after a complete ingest) and that bootstrap and
steady-state share the same component composition. There is no separate
"hash" step; ingest is the only path that writes the snapshot.

### S11: The removed-name sweep iterates the profile's name-declarable types

**Given** the fixture directory with a snapshot, edited so that one component is
removed from `alpha/module.json` while another leaf's prose still names it — and,
in a second variant with a `spec/profile.json` declaring an `endpoint` type
marked name-declarable, the same shape with a removed endpoint
**When** `runDiff(tmpdir)` is called on each
**Then** both variants report a `surviving_name` error naming the removed node,
because the sweep iterates the node types the resolved profile marks
name-declarable rather than a fixed pair; the default profile marks exactly
components and apis, so the swept set is unchanged and every sweep assertion
above holds

**Rationale**: A flagged type's removals must be as sweepable as the built-in
types' — the name tokenization rule is a fixed point precisely so that the sweep
works for every type the profile can mark.

### S9: A unit's text edit reaches exactly its carriers in the diff

**Given** the fixture directory at `spec_version` 2 with `alpha/claims.json` holding a statement owned by an `alpha` requirement that Comp1 implements and a statement owned by Comp1 and listed in `arch_comp1.md`, initialised with a snapshot taken after both existed
**When** the Comp1-owned statement's text is edited and `runDiff(tmpdir, "--json")` is called
**Then** the changes are exactly two modified leaves — the unit and Comp1 — the errors array is empty and the exit code is 0: a component-owned unit changes that component's leaf and obliges no other

### S10: Editing a requirement's unit obliges the requirement's implementers

**Given** the S9 fixture and snapshot
**When** the requirement-owned statement's text is edited with `arch_comp1.md` left unchanged, and `runDiff(tmpdir, "--json")` is called; then `arch_comp1.md` is given a real edit and the diff is run again
**Then** the first run reports the unit and the requirement modified and exits 2 with one `incomplete_change` error naming the requirement and Comp1 — through the hash composition, a unit edit is a change of the requirement that owns it, and the completeness rule applies to it unchanged; the second run reports Comp1 modified as well, with an empty errors array, and exits 0

**Rationale**: [[6f8284df92a2|Change completeness]] gains no unit-aware rule; these two scenarios prove the rule it already has reaches units through the leaf hashes alone.

## Edge Cases

### E1: `spex diff` on invalid spec directory

**Given** a directory that does not contain `project.json`
**When** `runDiff(badDir)` is called
**Then** exit code is non-zero (1)
**And** stderr contains an error message about the missing `project.json`

### E2: `spex diff` on corrupted snapshot

**Given** an initialised project whose snapshot file contains invalid JSON
**When** `runDiff(tmpdir)` is called
**Then** exit code is non-zero
**And** stderr reports a snapshot parse error with the file path and names
`spex doctor` — the state directory exists, so this is a broken project,
never a "run init" situation

### E2b: `spex diff` on a malformed profile is a single early refusal

**Given** an initialised project whose `spec/profile.json` is malformed (unparseable JSON, or a declaration the profile validation rejects)
**When** `runDiff(tmpdir)` is called
**Then** exit code is 1
**And** stderr carries the profile resolution's own single early error naming the profile file — no tree is built, no diff report is printed, and no cascade of downstream errors follows

**Rationale**: Per `arch_diff_command.md`, the command resolves the profile once per invocation before any tree is built and refuses a malformed one on the same pre-flight-style path as its other setup failures.

### E3: `spex diff` with no arguments defaults to current directory

**Given** the working directory is the fixture spec root
**When** `runDiff()` is called with no directory argument
**Then** it resolves `spec/` beneath the current working directory as the spec root
**And** `spex diff` takes no positional directory argument — the directory comes from `--spec-dir`

### E4: `spex diff` output is pipeable

**Given** the fixture directory with a snapshot
**When** `runDiff(tmpdir, "--json")` is called
**Then** stdout contains only the JSON payload, no ANSI color codes or
interactive formatting
**And** stderr is used for any progress or diagnostic messages

**Rationale**: Per the project's technical constraints, every subcommand must
be composable and pipeable. stdout is for data, stderr is for diagnostics.

### E5: `spex diff` exit code semantics

**Given** a valid spec directory with a snapshot
**When** `runDiff(tmpdir)` is called and there are changes but no
CompletenessChecker errors
**Then** exit code is 0 (changes found is not an error)
**When** `runDiff(tmpdir)` is called and there are no changes
**Then** exit code is 0
**When** `runDiff(tmpdir)` is called and the diff includes any
CompletenessChecker error (i.e. the `errors` array is non-empty)
**Then** exit code is 2
**And** the full diff (changes + errors) is still emitted on stdout
**And** the text output renders each finding under an `error(s):` heading
with each line prefixed `error:` — never `warning:`

**Rationale**: Both "changes found" and "no changes" are successful outcomes.
Non-zero exit codes are reserved for actual errors. CompletenessChecker
findings are errors (per `arch_completeness_checker.md`), and the pipeline
contract is that the downstream step (`spex plan`) refuses a diff with errors —
so the exit code MUST signal that refusal. Aligning text labels with JSON
labels (both call them errors) prevents the "looks like a warning, must be
advisory" trap that masks pipeline halts.

### E6: `spex diff --json` errors-array shape and text labels match

**Given** a valid spec directory and a snapshot, with at least one edit that
triggers a CompletenessChecker finding (e.g. a requirement leaf was modified
without its implementing component's content also changing)
**When** `runDiff(tmpdir, "--json")` is called
**Then** the JSON output has a top-level `errors` array (never `warnings`)
**And** each entry has `type`, `message`, `path`, `related` fields
**And** the corresponding text output (a separate run without `--json`)
labels the same entries with `error:`, not `warning:`

**Rationale**: Locks the terminology contract. JSON and text output are
synonyms — both call CompletenessChecker findings errors. A future
implementation that drifts back to `warning:` in text or `warnings:` in JSON
fails this test.

### E7: `spex diff` on an uninitialised directory is a not-a-project error

**Given** a fixture directory that was never initialised — no `.spex/` state
directory
**When** `runDiff(tmpdir)` is called
**Then** the exit code is the stable, documented not-a-spex-project code —
distinct from 1 (input error) and 2 (diff carrying errors)
**And** stderr names `spex init`
**And** nothing is reported as added

**Rationale**: The check that can actually fail, and the ambiguity this
lifecycle exists to remove: before it, a never-initialised project and a
properly initialised one whose first cycle had not run printed identical
everything-added output, and piping either into `spex plan` minted a full task
set. A read command refuses rather than guesses — and writes nothing.
