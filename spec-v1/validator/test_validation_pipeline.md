# Validation pipeline tests

## Setup

- [[7987439e482e]]
- [[ff0ae6275940]]
- [[fadf3e13387f]]
- [[fe841b2aecf9]]
- [[6a7114b771b0]]
- [[695ebf18a2a9]]
- [[3c9adba101f4]]
- [[77cc02160b1a]]
- [[8d410a0695ad]]
- [[06668504f339]]
- [[45c8626e550b]]
- [[16f7514b4a14]]
- [[7019a10853de]]
- [[991cc7218357]]
- [[f3b59a7b9a93]]
- [[2bc338f5c2db]]
- [[0771131a5d28]]
- [[9e4fb01c164a]]
- [[c67ee731210b]]
- [[0a6ce1a01656]]
- [[d77ac483ed76]]
- [[d7ef7105c89f]]
- [[1048e4e2c86d]]
- [[15ca97372a6b]]
- [[177f97e1a58a]]
- [[b07e861efa48]]
- [[cc564b259314]]
- [[9c7821e7f484]]
- [[f61e751fb16b]]
- [[13ba1af1a65f]]
- [[b966e7d77c7e]]

### Fixture Structure

- [[c3de47f14634]]

### CLI Invocation Pattern

- [[e4968a12d195]]

## Scenarios

### Command Scenarios

#### V1: A valid spec exits 0

- [[a26393fc7da6]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[a26393fc7da6]], [[936e3c36e968]], [[fec89f41f56b]]
- **Then** exit code is 0 (exit 0 when valid). Stdout contains JSON with `valid: true` (valid when no entries) and `error_count: 0` (no entries, no errors). — [[a26393fc7da6]], [[936e3c36e968]], [[fec89f41f56b]]

#### V2: A schema error exits 1

- [[d9aae697d006]]
- [[83b4363104e1]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[d9aae697d006]], [[83b4363104e1]]
- **Then** exit code is 1 (exit 1 when invalid). Stdout JSON has `valid: false`, `error_count >= 1`, and at least one error with `check: "schema"` (the project file checked against its schema). — [[83b4363104e1]], [[d9aae697d006]]

#### V3: A content error exits 1

- [[56c8f948feca]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[56c8f948feca]]
- **Then** exit code is 1 with a `"content"` check error in the output (exit 1 when invalid). — [[83b4363104e1]]

#### V4: A module cycle exits 1

- [[cc9c70b6fcd6]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[cc9c70b6fcd6]]
- **Then** exit code is 1 with a `"dag"` check error (exit 1 when invalid). — [[83b4363104e1]]

#### V6: A duplicated id exits 1

- [[c38ceb532347]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[c38ceb532347]]
- **Then** exit code is 1 with an `"id"` check error (exit 1 when invalid). — [[83b4363104e1]]

#### V7: A name mismatch exits 1

- [[832b21326813]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[832b21326813]]
- **Then** exit code is 1 with a `"name_consistency"` check error (exit 1 when invalid). — [[83b4363104e1]]

#### V8: Errors of several checkers, none short-circuiting

- [[696150e9053f]]
- [[792db82c89d8]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[696150e9053f]], [[792db82c89d8]], [[66646c2a0ec5]]
- **Then** exit code is 1 (exit 1 when invalid). The output JSON contains errors from at least three different checkers, `schema`, `content` and `dag` (every checker contributes), whatever the earlier checks found (no check short-circuits). — [[83b4363104e1]], [[66646c2a0ec5]], [[696150e9053f]], [[792db82c89d8]]

#### V9: The fixed order and the path sort

- [[97c3062ccee8]]
- [[68da13bc7aef]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[97c3062ccee8]], [[68da13bc7aef]], [[5417dc12743b]], [[9b2c1b16cce9]], [[935847d107cf]]
- **Then** every checker has contributed to the output (every checker contributes). The checks run in the order `flow_validation_pipeline.md` numbers (the fixed order, the schema check first), and the report is sorted by path (sorted by path alone), so entries from different checkers interleave by location (order does not place entries). Where one path collects several, assert the set and not the sequence: a `module.json` that will not parse, in a module carrying no units file, reports once per checker but `format` (ten entries, no format entry), all ten at that one path, carrying the `check` values `schema`, `content`, `link`, `id`, `id_derivation`, `dag`, `name_consistency`, `test_coverage`, `requirement_coverage` and `coupled_section`. Do not assert the order of those ten: the sort compares `path` alone (sorted by path alone), and tied entries come back in whatever order it produced. — [[696150e9053f]], [[97c3062ccee8]], [[5417dc12743b]], [[68da13bc7aef]], [[9b2c1b16cce9]], [[935847d107cf]], [[a8da83cee407]]

#### V10: Default spec directory, exit 0

- **When** `spex validate` is executed with no arguments. — [[2077cbc4b231]]
- **Then** it defaults to `spec/` and exit code is 0 (exit 0 when valid). — [[2077cbc4b231]], [[a26393fc7da6]]

#### V11: Explicit directory via the spec-dir flag, exit 0

- **When** `spex validate --spec-dir /tmp/myspec/` is executed. — [[2077cbc4b231]]
- **Then** it validates that directory and exits 0 (exit 0 when valid). — [[a26393fc7da6]]

#### V12: Non-existent directory, exit 1

- **When** `spex validate --spec-dir /tmp/nonexistent/` is executed. — [[2077cbc4b231]], [[83b4363104e1]]
- **Then** exit code is 1 with an error indicating the directory or `project.json` was not found (exit 1 when invalid). The output parses as JSON (one valid JSON report). — [[83b4363104e1]], [[695ebf18a2a9]]

#### V13: Self-validation

- [[24674074b718]]
- **When** `spex validate --spec-dir spec/` is executed from the repo root. — [[24674074b718]], [[765674d74140]]
- **Then** exit code is 0 (exit 0 when valid), which checks that the tool validates its own spec. While the spec carries no units file, the report is the one the ten earlier checks produce (the format check binds no unmigrated module, an unmigrated spec validates unchanged). — [[a26393fc7da6]], [[24674074b718]], [[a8da83cee407]], [[765674d74140]]

#### V14: Piped output, compact

- [[ccb6926a6f75]]
- **When** `spex validate --spec-dir tmp/spec/ | cat` is executed (stdout piped to cat, not a TTY). — [[ccb6926a6f75]]
- **Then** the output is a single line with no indentation (compact when stdout is no terminal, one JSON report). — [[ccb6926a6f75]], [[695ebf18a2a9]]

#### V15: An uncovered component exits 1

- [[55303dd58879]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[55303dd58879]], [[608302ddf449]]
- **Then** exit code is 1 with a `"test_coverage"` check error identifying the uncovered component (exit 1 when invalid, uncovered component reported, entry identifies the component). — [[83b4363104e1]], [[55303dd58879]], [[608302ddf449]]

#### V16: A declared derivation gap, exit 0

- [[beb6d73c7292]]
- [[406a1da2f580]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[beb6d73c7292]], [[406a1da2f580]], [[a59d4dd72bbe]], [[c45a00d33c24]], [[d58087cd9f32]]
- **Then** exit code is 0 (exit 0 when valid). Stdout JSON has `valid: true` (valid when no entries, notes leave a run valid), `error_count: 0` (no entries, no errors), `warning_count: 0` (always 0), and a `notes` array with one `pending_derivation` entry naming the requirement (reported as a note, a pending derivation validates). Removing the `derivation` field from the same fixture flips the run to exit 1 with the `requirement_coverage` error (an undeclared gap is an error); the pair of runs is what proves the field, and only the field, downgrades the finding. — [[a26393fc7da6]], [[936e3c36e968]], [[a59d4dd72bbe]], [[fec89f41f56b]], [[c45a00d33c24]], [[beb6d73c7292]], [[406a1da2f580]], [[d58087cd9f32]]

#### V17: Coupled section errors exit 1

- [[841d6251fffc]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[841d6251fffc]], [[caed206045e7]], [[4b48860b67bf]], [[673c1c04fce3]], [[5aaf82888422]], [[cf2c1970efef]]
- **Then** exit code is 1 (exit 1 when invalid). Stdout JSON has `valid: false` and at least two errors with `check: "coupled_section"`, each located at `project.json:/sections/<index>` (located at the section): one naming the absent module the first section expects (the coupled module must exist), one naming the duplicated section name (no two sections share a name). A run over the same spec with the module present, its `section.schema.json` in place, the section's body (envelope fields stripped) valid against that schema, and the duplicate removed exits 0 with no `coupled_section` error (exit 0 when valid, content judged by the module's schema). — [[83b4363104e1]], [[caed206045e7]], [[841d6251fffc]], [[4b48860b67bf]], [[673c1c04fce3]], [[5aaf82888422]], [[a26393fc7da6]], [[cf2c1970efef]]

#### V18: An unimplemented module requirement exits 1

- [[43152aefbd14]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[43152aefbd14]], [[11fc2e9bbd51]]
- **Then** exit code is 1 (exit 1 when invalid). Stdout JSON has `valid: false` and one error with `check: "requirement_coverage"` naming the requirement's id and name and stating that no component implements it (unimplemented requirement reported). Adding `implements: [<that id>]` to one of alpha's components flips the same run to exit 0 with no `requirement_coverage` error (exit 0 when valid, every module requirement implemented). — [[83b4363104e1]], [[11fc2e9bbd51]], [[43152aefbd14]], [[a26393fc7da6]]

#### V19: A migrated module held by the format check, its near-duplicate report moving no exit code

- [[68172daae820]]
- **When** `spex validate --spec-dir tmp/spec/` is executed, then again after Comp1's leaf drops one of its unit items. — [[68172daae820]], [[6296981043f0]], [[78fe965df9f4]], [[7dbd2c973528]], [[8b4a8aaed206]]
- **Then** the first run exits 0 with `valid: true`, no entry, and a `notes` array naming the near-duplicate pair and `alpha`'s pair count (near-duplicate pairs as notes, with the pair count, notes leave a run valid, valid when no entries). The second exits 1 with one error, `check: "format"`, located at the unlisted unit's node in the units file — `alpha/claims.json:/units/<unit id>` — whose message opens with `order`, names the unit and the leaf `alpha/arch_comp1.md` that does not list it, and states the fix (located at the units file at fault); the same notes appear beside it. — [[6296981043f0]], [[78fe965df9f4]], [[a59d4dd72bbe]], [[936e3c36e968]], [[7dbd2c973528]], [[8b4a8aaed206]]

## Edge Cases

### E1: Empty spec directory, exit 1

- **When** `spex validate --spec-dir tmp/empty/` is executed. — [[528f91e5fb7d]]
- **Then** exit code is 1 with a structured error about missing `project.json` (exit 1 when invalid), and the process ends without a panic or an unhandled exception (one valid JSON report). — [[83b4363104e1]], [[695ebf18a2a9]]

### E2: Zero modules

- [[22b1d4e6246c]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[22b1d4e6246c]]
- **Then** exit code is 1 with a `schema` check error (exit 1 when invalid): the project schema requires at least one module (`minItems: 1`), so [[651d5315eebf]] rejects the file before any structural check runs (the schema check first, rejected by the schema). — [[83b4363104e1]], [[d9aae697d006]], [[5417dc12743b]], [[22b1d4e6246c]]

### E4: Very large error count

- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[66646c2a0ec5]]
- **Then** count the errors in the JSON output: all 500 appear, with no "and N more..." line (every violation listed, no truncation). — [[66646c2a0ec5]]

### E5: Relative spec directory

- [[8a6dfe7dde34]]
- **When** the command runs. — [[8a6dfe7dde34]]
- **Then** it resolves `./spec/` to an absolute path before passing it to the checkers (resolved to an absolute path). Every error path in the output is read as relative to the spec directory (e.g., `alpha/module.json`), not an absolute filesystem path. — [[8a6dfe7dde34]]

### E6: Special characters in an entry

- **When** [[88dd4060cb44]] detects a mismatch and [[0f98ca780873]] serializes it. — [[832b21326813]], [[695ebf18a2a9]]
- **Then** the quote in the message field is escaped and the output parses as JSON (one valid JSON report). — [[695ebf18a2a9]]

### E7: Performance budget for the full pipeline

- [[88a9a267c684]]
- **When** `spex validate --spec-dir tmp/spec/` is executed. — [[88a9a267c684]]
- **Then** the full pipeline completes in under 1 second (under a second, [[b42c5cdf874b]]); each checker's time is measured against the node count to grow linearly or near-linearly. — [[88a9a267c684]]
