# Validation pipeline tests

## Setup

- [[7d6c4e249f4b]]
- [[ec1777c2f56b]]
- [[292ad84c00ef]]

### Fixture structure

- [[a91a97eef99f]]

### Dependency baseline

- [[51172d639d48]]
- [[18f22b2cb50a]]

### Command invocation

- [[e24c717fcc52]]
- [[e697704a90df]]

## Scenarios

### V1: Valid spec

- On a fully valid spec directory, with no schema errors, no missing content, no cycles, no id issues, no name mismatches and full test coverage, run `spex validate --spec-dir tmp/spec/` and read the exit code and, in the JSON on stdout, `valid` and `error_count`. — [[61f44569d179]], [[3402cce23817]], [[9bc43e153589]]

### V2: Schema error

- With the `name` field missing from `project.json`, run `spex validate --spec-dir tmp/spec/`, read the exit code and, in the JSON on stdout, `valid` and `error_count`, and look for at least one error with `check: "schema"`. — [[1f288fa2091d]], [[61f44569d179]], [[3402cce23817]], [[9bc43e153589]]

### V3: Content error

- With a component that references a content file that does not exist, run `spex validate --spec-dir tmp/spec/`, read the exit code and look in the output for an error whose `check` is `content`. — [[163ebd7edf35]], [[61f44569d179]]

### V4: DAG cycle

- On the two-module baseline, run `spex validate --spec-dir tmp/spec/`, read the exit code and look for an error whose `check` is `dag`. — [[51172d639d48]], [[7c5fe898c06a]], [[7cee665ff2f8]], [[61f44569d179]]

### V6: Duplicate id

- With two requirements of `alpha` that have the same id, run `spex validate --spec-dir tmp/spec/`, read the exit code and look for an error whose `check` is `id`. — [[8994378f0739]], [[61f44569d179]]

### V7: Name mismatch

- With the name `"alpha"` for the module in `project.json` and `name: "Alpha"` in `alpha/module.json`, run `spex validate --spec-dir tmp/spec/`, read the exit code and look for an error whose `check` is `name_consistency`. — [[241486131e64]], [[61f44569d179]]

### V8: Errors of several checkers

- On a spec with a schema error in `project.json`, a missing content file in `alpha` and a cycle in the module dependency graph, run `spex validate --spec-dir tmp/spec/`, read the exit code and look in the output JSON for errors from at least three different checkers: `schema`, `content` and `dag`. — [[6bed02d0bfe0]], [[61f44569d179]]

### V9: Order of the checkers

- On a spec with errors in every checker, one of whose modules carries a units file with a unit whose owner does not exist so that `format` has something to refuse, run `spex validate --spec-dir tmp/spec/`, collect the `check` values of the output, and read the sequence of the `path` values. — [[8f8fe0f83829]], [[6bed02d0bfe0]], [[ba12950b0180]]
- Where one path collects several entries, assert the set and not the sequence: for a `module.json` that will not parse, in a module that carries no units file, compare the `check` values of the entries at that one path as a set, and do not assert their order. — [[f9d543e6a3c4]], [[ba12950b0180]]

### V10: Default spec directory

- In a current working directory that contains a `spec/` subdirectory with a valid spec, run [[528f91e5fb7d]] with no arguments, and read which directory it validated and the exit code. — [[ae3ce07b37e4]], [[61f44569d179]]

### V11: Explicit spec directory

- With a valid spec at `/tmp/myspec/`, run `spex validate --spec-dir /tmp/myspec/`, and read which directory it validated and the exit code. — [[ae3ce07b37e4]], [[61f44569d179]]

### V12: Non-existent directory

- [[755755b41fe7]]
- With no directory at the path `/tmp/nonexistent/`, run `spex validate --spec-dir /tmp/nonexistent/`, read the exit code, parse the output as JSON and read the error in it. — [[755755b41fe7]], [[61f44569d179]], [[f41e42d5493e]]

### V13: Self-validation

- From the root of the spex-machina repository, run `spex validate --spec-dir spec/` on the repository's own `spec/` directory and assert that the exit code is 0; while that spec carries no units file, compare the report with the one that the ten checks before `format` produce. — [[4176b02562ce]], [[61f44569d179]], [[f309eebb5793]], [[4f24ef51963b]]

### V14: Piped output

- On a valid spec, run `spex validate --spec-dir tmp/spec/ | cat`, where stdout is piped to `cat` and is not a TTY, and look at the lines and the indentation of the JSON output. — [[f41e42d5493e]]

### V15: Test coverage error

- With a component of `alpha` that has no `test_section` coverage, and no other errors, run `spex validate --spec-dir tmp/spec/`, and read the exit code and the `message` of the error whose `check` is `test_coverage`. — [[a9d72308506c]], [[8e26b2fa6a18]], [[61f44569d179]]

### V16: Declared derivation gap

- On an otherwise valid spec whose `project.json` carries one requirement that declares `derivation: "pending"` and that no module requirement derives, run `spex validate --spec-dir tmp/spec/`, and read the exit code and, in the JSON on stdout, `valid`, `error_count`, `warning_count`, and the number, the `type` and the `message` of the entries in the `notes` array. — [[93dce49648f5]], [[8352cb7685ee]], [[6224603e1d67]], [[3402cce23817]], [[9bc43e153589]], [[75018259dff1]], [[61f44569d179]]
- Remove the `derivation` field from the same fixture, run the command again, and read the exit code and the `requirement_coverage` error: the pair of runs is what proves the downgrade by the field, and only the field. — [[93dce49648f5]], [[74ecaf12fd6a]], [[61f44569d179]]

### V17: Coupled section errors

- With a `sections` array in `project.json` that holds one entry of `type: "coupled"` whose `name` matches no module in `modules`, and a second entry whose `name` duplicates that of the first, run `spex validate --spec-dir tmp/spec/`, read the exit code and `valid` in the JSON on stdout, count the errors with `check: "coupled_section"`, which are at least two, and read the `path` of each and the name that it carries. — [[d60bd583948b]], [[4e3e6911a8bb]], [[24df96ee0faf]], [[110da6d58681]], [[45e545904053]], [[61f44569d179]]
- Run the command over the same spec with the module present, its `section.schema.json` in place, the body of the section, with the envelope fields stripped, valid against that schema, and the duplicate removed; read the exit code and look for errors with `check: "coupled_section"`. — [[c28a6ffe4b25]], [[bce3dbbe526a]], [[61f44569d179]]

### V18: Unimplemented module requirement

- On an otherwise valid spec whose module `alpha` declares one requirement that the `implements` of no component names, run `spex validate --spec-dir tmp/spec/`, read the exit code and, in the JSON on stdout, `valid`, and count the errors with `check: "requirement_coverage"` and read their `message`. — [[83bdfc328ad0]], [[509b0f723675]], [[3402cce23817]], [[61f44569d179]]
- Add `implements: [<that id>]` to one of the components of `alpha`, run the command again, and read the exit code and look for `requirement_coverage` errors. — [[83bdfc328ad0]], [[61f44569d179]]

### V19: Migrated module under the format check

- On an otherwise valid spec at `spec_version` 2 whose module `alpha` carries a conforming units file, with the leaf of `Comp1` listing each unit that `Comp1` owns once under its declared headings, and with two statements that share all but one word while the similarity threshold of the profile is below their Jaccard, run `spex validate --spec-dir tmp/spec/`, and read the exit code, `valid`, `errors` and the near-duplicate notes in the `notes` array. — [[038855608f30]], [[3402cce23817]], [[61f44569d179]]
- Drop one of the unit items from the leaf of `Comp1`, run the command again, and read the exit code and the one error, with `check: "format"`: compare its `path` with `alpha/claims.json:/units/<unit id>`, the node of the unlisted unit in the units file, and read its `message`, which names besides the unit also the leaf `alpha/arch_comp1.md` that does not list it; compare the notes beside the error with those of the first run. — [[f8935b926c7d]], [[0bf49741be81]], [[038855608f30]], [[61f44569d179]]

## Edge Cases

### E1: Empty spec directory

- On an empty directory with no files, run `spex validate --spec-dir tmp/empty/`, read the exit code and the error in the report, and assert that the run ends in no panic and no unhandled exception. — [[755755b41fe7]], [[61f44569d179]]

### E2: Zero modules

- [[d53fed5dfb67]]
- [[2c7513d1af79]]
- With `modules: []` in `project.json`, run `spex validate --spec-dir tmp/spec/`, and read the exit code and the `check` of the reported error. — [[d53fed5dfb67]], [[61f44569d179]]

### E4: Very large error count

- On a spec with 500 validation errors across all checkers, run `spex validate --spec-dir tmp/spec/` and count the errors in the JSON output against the 500. — [[6bed02d0bfe0]]

### E5: Relative spec directory

- From the root of the repository, run `spex validate --spec-dir ./spec/`, read the path that the command passes to the checkers in place of `./spec/`, and read the error paths in the output. — [[a74ef7530b36]], [[5455e6ca632d]]

### E6: Special characters in an error

- With a module name that contains a quote character, as `name: "it's"`, let [[88dd4060cb44]] detect a mismatch and [[0f98ca780873]] serialize it, then parse the output as JSON and read the `message` field. — [[b23992f72d0a]]

### E7: Performance budget of the full pipeline

- [[e5a1a2f9949c]]
- On a spec with 100 modules, and 10 requirements, 5 components and 5 `test_sections` per module, which makes 2000 module-scoped nodes plus the 100 module declarations themselves, run `spex validate --spec-dir tmp/spec/`, and hold the time of the full pipeline against the limit of fast validation and the time of each checker against the node count. — [[9cace3496a8f]], [[e5a1a2f9949c]]
