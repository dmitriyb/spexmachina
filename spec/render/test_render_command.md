# Render Command Tests

## Setup

All scenarios invoke the `spex render` CLI command against a temporary spec directory containing a valid spec fixture. The fixture is the multi-module spec the render command test builds in place:

- `project.json` with 2 modules (alpha, beta) and project-level requirements
- Module alpha: 2 components with content leaves, 1 test_section, 1 data_flow
- Module beta: 1 component with content leaf, 1 test_section

No `spex` process is spawned. Each scenario assembles the command tree itself, hands it the scenario's arguments and runs it in place, capturing what the command writes to stdout and collecting stderr in a separate buffer. That still exercises the CLI path — flag parsing, argument handling and the stdout/stderr split — but it observes a returned error where a spawned process would have an exit status. So where a scenario below says "exit code 0" the assertion made is that the command returned no error, and "exit code 1" is that it returned one; turning that error into an exit status is the CLI entry point's step, asserted where that step lives rather than here. Where a scenario instead describes a shell pipeline, what it pins is the shape of the output such a pipeline consumes.

**Spec directory:** scenarios point the command at the fixture with `--spec-dir`. S7 passes a directory positionally and exists to check that this form is rejected.

## Scenarios

### S1: Default format produces markdown

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir>` is executed with no `--format` flag.

**Then:**
- Exit code is 0
- Stdout contains markdown output starting with `# ` (project heading)
- Output matches the same content as `spex render --spec-dir <dir> --format markdown`

### S2: Explicit markdown format

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format markdown` is executed.

**Then:**
- Exit code is 0
- Stdout contains a collated markdown document
- Output includes project heading, project requirements, and per-module sections
- Output contains inlined content from `arch_*.md` and `flow_*.md` files; test_sections are not rendered in markdown
- Stderr is empty

### S3: DOT format output

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format dot` is executed.

**Then:**
- Exit code is 0
- Stdout starts with `digraph spec {`
- Output contains `subgraph cluster_alpha` and `subgraph cluster_beta`
- Output ends with `}`
- Stderr is empty


### S3b: DOT output carries the declared shapes and edge labels
**Given** the leaf's fixture: module `alpha` with two components of which the second `implements` a module requirement and `uses` the first, a data_flow that `uses` both, and module `beta` declaring `requires_module` on alpha.
**When** `spex render --spec-dir <dir> --format dot` is executed.
**Then** exit code is 0 and stdout declares each module as `shape=folder`, each module requirement as `shape=box`, each component as `shape=component` and the data_flow as `shape=ellipse`; every node's label is its declared name; and one edge per declared relationship, every edge carrying `label="<edge kind>"` — `implements` and `requires_module` drawn solid, `uses` dotted, `preq_id` dashed. `rankdir=LR` appears once at the top of the graph.

### S4: JSON format output

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format json` is executed.

**Then:**
- Exit code is 0
- Stdout is valid JSON
- Parsed JSON has top-level `"nodes"` and `"edges"` arrays
- Nodes array contains project, module, requirement, component, data_flow and test_section entries
- Stderr is empty

### S5: Output is written to stdout only (composable)

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format json` is executed.

**Then:**
- All rendered content appears on stdout
- No files are created or modified in the spec directory or working directory
- The command produces no side effects beyond stdout output

### S6: Piping to downstream tools

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format json | jq '.nodes | length'` is executed in a shell.

**Then:**
- The pipeline completes with exit code 0
- Output is a single integer representing the total node count
- This verifies the JSON output is well-formed and pipeable

**When** `spex render --spec-dir <dir> --format dot | dot -Tsvg` is executed (if graphviz is available).

**Then:**
- The pipeline completes with exit code 0
- Output is valid SVG
- This verifies the DOT output is syntactically correct

### S7: Positional arguments are rejected

**Given** a valid spec directory at `/tmp/test-spec`.

**When** `spex render /tmp/test-spec` is executed.

**Then:**
- Exit code is 1
- The command does not render anything: the spec directory comes from `--spec-dir` only, and a positional argument is an error, never silently ignored

### S8: Current directory as spec root via the flag

**Given** the working directory is a valid spec root (contains `project.json` and module subdirectories).

**When** `spex render --spec-dir .` is executed.

**Then:**
- The command uses the working directory as the spec root
- Exit code is 0
- Output is the rendered spec

### S9: Markdown output round-trip consistency

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format markdown` is executed twice.

**Then:**
- Both invocations produce byte-identical output
- This validates determinism: same input always produces same output, with no timestamps, random values, or non-deterministic ordering

### S10: JSON output determinism

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format json` is executed twice.

**Then:**
- Both invocations produce byte-identical JSON
- Node ordering is deterministic (declaration order, not random map iteration)
- Edge ordering is deterministic

### S11: `--slim` reduces the JSON graph to nodes

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format json --slim` is executed.

**Then:**
- The command returns no error, and stdout is valid JSON
- The document carries no `edges` key at all, and its `nodes` array is non-empty
- No node carries a `content` or a `description` key
- The output is strictly smaller than the same spec rendered with `--format json` alone, and none of the inlined content-leaf text appears in it

### S12: The migrated baseline renders as text, equal to its golden file

**Given** the baseline fixture the format conformance tests commit — one spec directory at `spec_version` 2 holding lifecycle and adapters, both written as owned, ordered units — and one golden markdown file for the whole fixture.
**When** `spex render --spec-dir <fixture> --format markdown` is executed over it.
**Then** exit code 0 and stdout equals the golden file byte for byte. No link syntax survives in the output: every leaf item is replaced by its unit's text in leaf order, every step appears as authored, every link inside a sentence reads as a term's or exit code's label or a node's name, every requirement is followed by the statements and rationale it owns, every api's units appear under its slots, and a rationale's trailing list renders as a nested list of the listed units' text.

### S13: An unmigrated spec renders exactly as before

**Given** the multi-module fixture of this section, which carries no units file.
**When** `spex render --spec-dir <dir> --format markdown` is executed.
**Then** stdout is byte-identical to what the binary that predates units writes for the same fixture.

### S14: Units reach the JSON graph and not DOT

**Given** the baseline fixture of S12.
**When** `spex render --format json`, `spex render --format json --slim` and `spex render --format dot` are executed over it.
**Then** each exits 0; the JSON graph carries every unit as a node of type `claim` with its kind and text and one edge to its owner, the slim table carries every unit's id, type, name and module, and the DOT output carries no unit and no edge to one.

## Edge Cases

### E1: Invalid format flag

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format xml` is executed.

**Then:**
- Exit code is 1 (non-zero)
- Stderr contains an error message indicating `xml` is not a valid format
- Stdout is empty (no partial output)
- The error message lists the valid formats: markdown, dot, json

### E2: Non-existent spec directory

**Given** the path `/tmp/nonexistent-spec-dir` does not exist.

**When** `spex render --spec-dir /tmp/nonexistent-spec-dir` is executed.

**Then:**
- Exit code is 1
- Stderr contains an error message indicating the directory does not exist
- Stdout is empty

### E3: Spec directory missing project.json

**Given** a directory exists but contains no `project.json`.

**When** `spex render --spec-dir <dir>` is executed.

**Then:**
- Exit code is 1
- Stderr contains an error message about missing `project.json`
- Stdout is empty (no partial output on error)

### E4: Spec with broken content reference

**Given** a spec where a component references `arch_missing.md` which does not exist on disk.

**When** `spex render --spec-dir <dir>` is executed.

**Then:**
- Exit code is 1
- Stderr identifies the missing content file and which component references it
- Stdout is empty

### E5: Large spec performance

**Given** a spec with 15 modules, each containing 8 components with content leaves averaging 2KB each.

**When** `spex render --spec-dir <dir> --format json` is executed.

**Then:**
- The command completes within 2 seconds
- All modules, components, and content are present in the output
- Memory usage stays reasonable (no unbounded buffering)

### E6: Stderr and stdout separation

**Given** a spec with a validation warning (e.g., a component with no `implements` edges).

**When** `spex render --spec-dir <dir> --format markdown` is executed.

**Then:**
- Any warnings or diagnostics go to stderr
- The rendered output goes to stdout
- A downstream pipe reading stdout receives only the rendered content, not mixed with diagnostics

### E7: Exit code contract

**Given** various inputs.

**Then** the exit code follows the convention:
- 0: success, rendered output on stdout
- 1: error (missing files, invalid format, parse failure), error details on stderr, nothing on stdout

There is no third outcome: the command either returns without error or returns one. Which exit status the entry point then gives an error is that step's contract, not this leaf's, per the premise above.

### E8: Empty flag value

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format ""` is executed.

**Then:**
- Exit code is 1
- Stderr contains an error message indicating the format is invalid or empty
- Alternatively, the empty string is treated as the default (markdown) -- either behavior is acceptable as long as it is consistent and documented

### E9: Help flag

**Given** the Setup fixture — a temporary spec directory holding the valid multi-module spec — with the command tree assembled in place rather than a process spawned.

**When** `spex render --help` is executed.

**Then:**
- Exit code is 0
- Output describes the render command usage
- Lists the available `--format` options (markdown, dot, json)
- Documents no positional argument — the usage line names the command and flags only

### E10: `--slim` on any format but json

**Given** a valid spec directory.

**When** `spex render --spec-dir <dir> --format markdown --slim` is executed, and again with `--format dot --slim`.

**Then:**
- Both invocations fail rather than silently ignoring the flag
- The error message says `--slim requires --format json`
- The spec directory both invocations are pointed at is a valid one, so the refusal is attributable to the flag combination alone and cannot be a read failure wearing the wrong message. That the check also runs before the directory is read is RenderCommand's contract, asserted there rather than here; this scenario does not exercise an unreadable spec
